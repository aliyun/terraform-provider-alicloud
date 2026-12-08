package bailian

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the Model Studio
// (百炼/Bailian) service. Only the two data sources are declared here: the
// package carries no managed resources, so future resource registrations can
// extend this declaration without disturbing the data sources.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "ModelStudio",
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_bailian_models", Factory: NewBailianModelsDataSource},
			{TypeName: "alicloud_bailian_workspaces", Factory: NewBailianWorkspacesDataSource},
		},
	}
}
