package hsm

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the HSM service.
// All public types are native Framework implementations.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Hsm",
		Category: "HSM",
		Resources: []conns.Resource{
			{TypeName: "alicloud_hsm_cluster", Factory: NewClusterResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_hsm_clusters", Factory: NewClustersDataSource},
			{TypeName: "alicloud_hsm_instances", Factory: NewInstancesDataSource},
		},
	}
}
