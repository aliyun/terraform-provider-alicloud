package emrserverlessspark

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the EMR Serverless
// Spark service.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "EmrServerlessSpark",
		Category: "EMR Serverless Spark",
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_emr_serverless_spark_workspace",
				Factory:  NewWorkspaceResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_emr_serverless_spark_workspaces",
				Factory:  NewWorkspacesDataSource,
			},
		},
	}
}
