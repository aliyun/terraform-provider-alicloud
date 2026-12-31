package appstreaming

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the App Streaming
// service.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "appstreaming",
		Category: "App Streaming",
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_app_streaming_apps",
				Factory:  NewAppsDataSource,
			},
		},
	}
}
