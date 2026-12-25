package autoscaling

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage registers the Auto Scaling (Ess) Framework Resource types.
// The SDKv2 alarm resources remain in the legacy ess package; this package
// carries the namespace-normalized types that map to CloudSpec AutoScaling.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Ess",
		Category: "Auto Scaling",
		Resources: []conns.Resource{
			{TypeName: "alicloud_auto_scaling_alarm_task", Factory: NewAlarmTaskResource},
		},
	}
}
