package realtimecompute

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the Realtime Compute
// service (foasconsole 2021-10-28, ververica 2022-07-18). All
// migrated types are SDKv2; alicloud_realtime_compute_vvp_namespace,
// alicloud_realtime_compute_vvp_namespaces,
// alicloud_realtime_compute_policies, alicloud_realtime_compute_custom_role
// and alicloud_realtime_compute_custom_roles are Framework.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "RealtimeCompute",
		Category: "Realtime Compute",
		SDKDataSources: []conns.SDKDataSource{
			{
				TypeName: "alicloud_realtime_compute_variables",
				Factory:  DataSourceRealtimeComputeVariables,
			},
			{
				TypeName: "alicloud_realtime_compute_members",
				Factory:  DataSourceRealtimeComputeMembers,
			},
			{
				TypeName: "alicloud_realtime_compute_sql_files",
				Factory:  DataSourceRealtimeComputeSqlFiles,
			},
		},
		SDKResources: []conns.SDKResource{
			{
				TypeName: "alicloud_realtime_compute_namespace",
				Factory:  ResourceRealtimeComputeNamespace,
			},
			{
				TypeName: "alicloud_realtime_compute_variable",
				Factory:  ResourceRealtimeComputeVariable,
			},
			{
				TypeName: "alicloud_realtime_compute_member",
				Factory:  ResourceRealtimeComputeMember,
			},
			{
				TypeName: "alicloud_realtime_compute_sql_file",
				Factory:  ResourceRealtimeComputeSqlFile,
			},
			{
				TypeName: "alicloud_realtime_compute_deployment",
				Factory:  ResourceRealtimeComputeDeployment,
			},
			{
				TypeName: "alicloud_realtime_compute_job",
				Factory:  ResourceRealtimeComputeJob,
			},
			{
				TypeName: "alicloud_realtime_compute_vvp_instance",
				Factory:  ResourceRealtimeComputeVvpInstance,
			},
		},
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_realtime_compute_vvp_namespace",
				Factory:  NewVvpNamespaceResource,
			},
			{
				TypeName: "alicloud_realtime_compute_custom_role",
				Factory:  NewCustomRoleResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_realtime_compute_vvp_namespaces",
				Factory:  NewVvpNamespacesDataSource,
			},
			{
				TypeName: "alicloud_realtime_compute_policies",
				Factory:  NewPoliciesDataSource,
			},
			{
				TypeName: "alicloud_realtime_compute_custom_roles",
				Factory:  NewCustomRolesDataSource,
			},
		},
	}
}
