package pai

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage registers the PAI service resources relocated from the root
// alicloud package. ServicePackage is in the same package and references the
// package-private SDKv2 factory and the exported Framework resource factory directly.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "PAI",
		Category: "PAI",
		Resources: []conns.Resource{
			{TypeName: "alicloud_pai_resource_log", Factory: NewResourceLogResource},
		},
		SDKResources: []conns.SDKResource{
			{TypeName: "alicloud_pai_service", Factory: resourceAliCloudPaiService},
		},
	}
}
