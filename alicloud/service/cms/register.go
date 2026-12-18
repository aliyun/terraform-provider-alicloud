package cms

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage returns the registration declaration of the Cms service. The
// package holds the Cms 2.0 event subscription; the older CloudMonitor types
// stay in their existing packages and are registered there.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Cms",
		Category: "Cloud Monitor Service",
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_cms_alert_webhook",
				Factory:  NewAlertWebhookResource,
			},
			{
				TypeName: "alicloud_cms_subscription",
				Factory:  NewSubscriptionResource,
			},
		},
	}
}
