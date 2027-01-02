package live

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "live",
		Category: "Live",
		SDKResources: []conns.SDKResource{
			{
				TypeName: "alicloud_live_caster",
				Factory:  ResourceLiveCaster,
			},
			{
				TypeName: "alicloud_live_domain",
				Factory:  ResourceLiveDomain,
			},
		},
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_live_live_a_i_subtitle",
				Factory:  NewLiveAISubtitleResource,
			},
			{
				TypeName: "alicloud_live_live_a_i_studio",
				Factory:  NewLiveAIStudioResource,
			},
			{
				TypeName: "alicloud_live_private_line",
				Factory:  NewLivePrivateLineResource,
			},
			{
				TypeName: "alicloud_live_playlist",
				Factory:  NewLivePlaylistResource,
			},
			{
				TypeName: "alicloud_live_record_notify_config",
				Factory:  NewLiveRecordNotifyConfigResource,
			},
			{
				TypeName: "alicloud_live_live_snapshot_notify_config",
				Factory:  NewLiveLiveSnapshotNotifyConfigResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_live_playlist",
				Factory:  NewLivePlaylistDataSource,
			},
		},
	}
}
