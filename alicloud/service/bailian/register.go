package bailian

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the Model Studio
// (百炼/Bailian) service. The managed resources are implemented with the
// Terraform Plugin Framework; the data sources are declared alongside them so
// the package registers both.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "ModelStudio",
		Category: "Bailian (Model Studio)",
		Resources: []conns.Resource{
			{TypeName: "alicloud_bailian_workspace", Factory: NewBailianWorkspaceResource},
			{TypeName: "alicloud_bailian_api_key", Factory: NewBailianApiKeyResource},
			{TypeName: "alicloud_bailian_workspace_member", Factory: NewBailianWorkspaceMemberResource},
			{TypeName: "alicloud_bailian_model_permission", Factory: NewBailianModelPermissionResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_bailian_models", Factory: NewBailianModelsDataSource},
			{TypeName: "alicloud_bailian_workspaces", Factory: NewBailianWorkspacesDataSource},
		},
	}
}
