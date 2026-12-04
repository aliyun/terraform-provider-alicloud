package dlfnext

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the DlfNext service.
// Both public types are native Framework implementations.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name: "DlfNext",
		Resources: []conns.Resource{
			{TypeName: "alicloud_dlf_next_catalog", Factory: NewCatalogResource},
			{TypeName: "alicloud_dlf_next_permission", Factory: NewPermissionResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_dlf_next_catalogs", Factory: NewCatalogsDataSource},
			{TypeName: "alicloud_dlf_next_permissions", Factory: NewPermissionsDataSource},
		},
	}
}
