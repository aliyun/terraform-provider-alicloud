package bailian

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const bailianWorkspacesDataSourceTypeName = "alicloud_bailian_workspaces"

var (
	_ datasource.DataSource              = &bailianWorkspacesDataSource{}
	_ datasource.DataSourceWithConfigure = &bailianWorkspacesDataSource{}
)

func NewBailianWorkspacesDataSource() datasource.DataSource {
	return &bailianWorkspacesDataSource{}
}

type bailianWorkspacesDataSource struct {
	fwadapt.DataSourceBase
}

// bailianWorkspaceAttrTypes is the element shape of the workspaces list. A
// plain list attribute with an object element type is used because protocol v5
// cannot express nested attributes (the canonical fwadapt list-of-objects
// pattern), mirroring data_source_metric_list. The element carries no "id"
// field: the workspace identifier is workspace_id, and an aliased second id
// key would have to be documented as a nested attribute for the docs
// consistency gate.
var bailianWorkspaceAttrTypes = map[string]attr.Type{
	"workspace_id":   types.StringType,
	"workspace_name": types.StringType,
	"service_site":   types.StringType,
	"api_host":       types.StringType,
	"region":         types.StringType,
	"gmt_create":     types.Int64Type,
}

var bailianWorkspaceObjectType = types.ObjectType{AttrTypes: bailianWorkspaceAttrTypes}

type bailianWorkspacesDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	WorkspaceName types.String `tfsdk:"workspace_name"`
	Ids           []string     `tfsdk:"ids"`
	Names         []string     `tfsdk:"names"`
	Workspaces    types.List   `tfsdk:"workspaces"`
	OutputFile    types.String `tfsdk:"output_file"`
}

func (d *bailianWorkspacesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bailianWorkspacesDataSourceTypeName
}

func (d *bailianWorkspacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides a list of Model Studio (百炼) workspaces in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source.",
			},
			"workspace_name": schema.StringAttribute{
				Optional:    true,
				Description: "A fuzzy workspace name filter. Only workspaces whose name contains this substring are returned.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of workspace ids.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of workspace names.",
			},
			"workspaces": schema.ListAttribute{
				Computed:    true,
				ElementType: bailianWorkspaceObjectType,
				Description: "A list of workspaces. Each element contains the following attributes: workspace_id, workspace_name, service_site, api_host, region, gmt_create.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save data source results (after running `terraform plan`).",
			},
		},
	}
}

func (d *bailianWorkspacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model bailianWorkspacesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	items, err := NewService(d.Meta()).ListWorkspaces(ctx, model.WorkspaceName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWorkspaces", bailianWorkspacesDataSourceTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, bailianWorkspacesDataSourceTypeName, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	logs.AddDebug("ListWorkspaces", items)

	ids := make([]string, 0, len(items))
	names := make([]string, 0, len(items))
	values := make([]attr.Value, 0, len(items))
	for i, object := range items {
		// the workspace identity is validated before it enters the state —
		// fmt.Sprint on a missing key renders "<nil>", which would fabricate a
		// fake id into ids and the data-source id hash. An element without its
		// identity is a response shape anomaly and fails the Read.
		workspaceId, err := bailianElementIdentity(object, "workspaceId")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping workspaces[%d]", bailianWorkspacesDataSourceTypeName, i),
				errs.WrapErrorf(err, errs.DataDefaultErrorMsg, bailianWorkspacesDataSourceTypeName, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ids = append(ids, workspaceId)
		// a missing, null or non-string name is a legal omission (the
		// published schema pins no element field as required), so names keeps
		// the element's position with an empty string and stays parallel to
		// ids; the element's own workspace_name attribute maps the omission to
		// null below.
		name, _ := object["workspaceName"].(string)
		names = append(names, name)
		values = append(values, types.ObjectValueMust(bailianWorkspaceAttrTypes, map[string]attr.Value{
			"workspace_id":   types.StringValue(workspaceId),
			"workspace_name": bailianString(object, "workspaceName"),
			"service_site":   bailianString(object, "serviceSite"),
			"api_host":       bailianString(object, "apiHost"),
			"region":         bailianString(object, "region"),
			"gmt_create":     bailianInt64(object, "gmtCreate"),
		}))
	}

	list, diags := types.ListValue(bailianWorkspaceObjectType, values)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Workspaces = list
	model.Ids = ids
	model.Names = names
	model.Id = types.StringValue(helper.DataResourceIdHash(ids))

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, items); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", bailianWorkspacesDataSourceTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// CreateWorkspace creates a Model Studio workspace and returns its id. It is
// exposed so the workspaces data source acceptance test can provision a
// workspace out-of-band: the package declares data sources only — no managed
// workspace resource — so the test provisions through the service, and the
// call lives in this file beside the data source whose test consumes it. The
// Create API carries no ClientToken, so the call uses NonIdempotentWritePolicy
// with SDK auto-retry off: only pre-execution throttling rejections are
// retried, and transport/5xx failures surface immediately rather than risking
// a duplicate workspace.
func (s *Service) CreateWorkspace(name, serviceSite string) (string, error) {
	client := s.client
	action := "/modelstudio/workspaces"
	query := bailianQuery(
		"workspaceName", name,
		"serviceSite", serviceSite,
	)
	response, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaPost(bailianProduct, bailianVersion, action, query, nil, nil, false)
	})
	logs.AddDebug("CreateWorkspace", response, query)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, name, "CreateWorkspace", errs.AlibabaCloudSdkGoERROR)
	}
	// CreateWorkspace returns the new workspace under a "workspace" key; the
	// client already unwraps the outer "body", so both shapes are tolerated.
	if object, ok := response["workspace"].(map[string]interface{}); ok {
		return fmt.Sprint(object["workspaceId"]), nil
	}
	return fmt.Sprint(response["workspaceId"]), nil
}
