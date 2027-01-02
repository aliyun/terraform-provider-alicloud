package maxcompute

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	functionTypeName      = "alicloud_max_compute_function"
	functionReadTimeout   = time.Minute
	functionCreateTimeFmt = "2006-01-02T15:04:05.000Z07:00"
)

var (
	_ datasource.DataSource              = &functionDataSource{}
	_ datasource.DataSourceWithConfigure = &functionDataSource{}
)

func NewFunctionDataSource() datasource.DataSource {
	return &functionDataSource{}
}

type functionDataSource struct {
	fwadapt.DataSourceBase
}

type functionModel struct {
	Id           types.String `tfsdk:"id"`
	ProjectName  types.String `tfsdk:"project_name"`
	FunctionName types.String `tfsdk:"function_name"`
	Owner        types.String `tfsdk:"owner"`
	Schema       types.String `tfsdk:"schema"`
	CreateTime   types.String `tfsdk:"create_time"`
	Class        types.String `tfsdk:"class"`
	Resources    types.String `tfsdk:"resources"`
}

type functionInfoAPIResponse struct {
	Name         *string `json:"name"`
	Owner        *string `json:"owner"`
	Schema       *string `json:"schema"`
	Resources    *string `json:"resources"`
	CreationTime *int64  `json:"creationTime"`
	Class        *string `json:"class"`
}

func (d *functionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = functionTypeName
}

func (d *functionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides information about an Alibaba Cloud MaxCompute function.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, in the format `<project_name>:<function_name>`.",
			},
			"project_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the MaxCompute project that contains the function. This is the `projectName` path parameter of the GetFunctionInfo API.",
			},
			"function_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the MaxCompute function. This is the `functionName` path parameter of the GetFunctionInfo API.",
			},
			"owner": schema.StringAttribute{
				Computed:    true,
				Description: "The Alibaba Cloud account ID of the function owner.",
			},
			"schema": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the Schema to which the function belongs.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the function in UTC, in RFC3339 format with millisecond precision, for example `2027-01-01T09:08:19.000Z`.",
			},
			"class": schema.StringAttribute{
				Computed:    true,
				Description: "The class path that implements the function.",
			},
			"resources": schema.StringAttribute{
				Computed:    true,
				Description: "The full names of the resources referenced by the function, returned as a string, for example `[example_project.example_schema.example.jar]`.",
			},
		},
	}
}

func (d *functionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model functionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectName := model.ProjectName.ValueString()
	functionName := model.FunctionName.ValueString()
	if projectName == "" || functionName == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", functionTypeName),
			"project_name and function_name must not be empty.",
		)
		return
	}

	client := d.Meta()
	action := functionInfoAction(projectName, functionName)
	response, err := functionGet(ctx, client, action)
	logs.AddDebug(action, response, map[string]interface{}{"projectName": projectName, "functionName": functionName})
	if err != nil {
		if functionNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: function not found", functionTypeName),
				fmt.Sprintf("The MaxCompute function %q in project %q does not exist: %s", functionName, projectName, err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetFunctionInfo", functionTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, functionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	data, ok := functionData(response)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing response", functionTypeName),
			fmt.Sprintf("The GetFunctionInfo response did not contain a data object for function %q in project %q. Top-level response fields: %s.", functionName, projectName, functionResponseFields(response)),
		)
		return
	}

	model, diags := functionModelFromAPI(projectName, functionName, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func functionInfoAction(projectName string, functionName string) string {
	return fmt.Sprintf("/api/v1/projects/%s/functions/%s", url.PathEscape(projectName), url.PathEscape(functionName))
}

func functionGet(ctx context.Context, client *tfclient.AliyunClient, action string) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, functionReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaWithContext(ctx, "GET", "MaxCompute", "2022-01-04", action, nil, nil, nil)
	})
}

func functionNotFound(err error) bool {
	if errs.NotFoundError(err) {
		return true
	}
	return errs.IsExpectedErrors(err, []string{"OBJECT_NOT_EXIST", "ODPS-0423111", "ODPS-0420111", "PROJECT_NOT_FOUND"})
}

func functionResponseFields(response map[string]interface{}) string {
	fields := make([]string, 0, len(response))
	for field := range response {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return strings.Join(fields, ", ")
}

func functionData(response map[string]interface{}) (map[string]interface{}, bool) {
	if response == nil {
		return nil, false
	}
	data, ok := response["data"].(map[string]interface{})
	return data, ok
}

func functionModelFromAPI(projectName string, functionName string, data map[string]interface{}) (functionModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	raw, err := json.Marshal(data)
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: encoding response", functionTypeName), err.Error())
		return functionModel{}, diags
	}
	var payload functionInfoAPIResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: decoding response", functionTypeName), err.Error())
		return functionModel{}, diags
	}
	if payload.Name != nil && *payload.Name != "" && !strings.EqualFold(*payload.Name, functionName) {
		diags.AddError(
			fmt.Sprintf("Reading %s: unexpected function identity", functionTypeName),
			fmt.Sprintf("Requested function %q in project %q, but GetFunctionInfo returned function %q.", functionName, projectName, *payload.Name),
		)
		return functionModel{}, diags
	}

	return functionModel{
		Id:           types.StringValue(projectName + ":" + functionName),
		ProjectName:  types.StringValue(projectName),
		FunctionName: types.StringValue(functionName),
		Owner:        functionString(payload.Owner),
		Schema:       functionString(payload.Schema),
		CreateTime:   functionCreateTime(payload.CreationTime),
		Class:        functionString(payload.Class),
		Resources:    functionString(payload.Resources),
	}, diags
}

func functionCreateTime(value *int64) types.String {
	if value == nil || *value <= 0 {
		return types.StringNull()
	}
	return types.StringValue(time.UnixMilli(*value).UTC().Format(functionCreateTimeFmt))
}

func functionString(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(*value)
}
