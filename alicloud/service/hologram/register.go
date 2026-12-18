package hologram

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the Hologram service.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Hologram",
		Category: "Hologres",
		SDKResources: []conns.SDKResource{
			{
				TypeName: "alicloud_hologram_instance",
				Factory:  ResourceInstance,
			},
		},
	}
}
