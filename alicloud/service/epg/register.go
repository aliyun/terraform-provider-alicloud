package epg

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage registers the EPG product's Framework resources and data
// sources that live in this product subpackage.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Epg",
		Category: "Egress Proxy Gateway (EPG)",
		Resources: []conns.Resource{
			{TypeName: "alicloud_epg_egress_proxy_configuration", Factory: NewEgressProxyConfigurationResource},
			{TypeName: "alicloud_epg_egress_proxy_rule_group", Factory: NewEgressProxyRuleGroupResource},
			{TypeName: "alicloud_epg_egress_proxy_rule", Factory: NewEgressProxyRuleResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_epg_egress_proxy_configurations", Factory: NewEgressProxyConfigurationsDataSource},
			{TypeName: "alicloud_epg_egress_proxy_rule_groups", Factory: NewEgressProxyRuleGroupsDataSource},
		},
	}
}
