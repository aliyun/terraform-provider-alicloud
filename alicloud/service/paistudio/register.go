package paistudio

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the PaiStudio
// (PAI Studio, API version 2022-01-12) service. The resource is implemented
// with the Terraform Plugin Framework.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "PaiStudio",
		Category: "PAI Studio",
		Resources: []conns.Resource{
			{TypeName: "alicloud_pai_resource_group", Factory: NewResourceGroupResource},
		},
	}
}
