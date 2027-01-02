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
			{TypeName: "alicloud_epg_egress_proxy_configuration_rule_group_attachment", Factory: NewEgressProxyConfigurationRuleGroupAttachmentResource},
			{TypeName: "alicloud_epg_egress_proxy_rule_group", Factory: NewEgressProxyRuleGroupResource},
			{TypeName: "alicloud_epg_egress_proxy_rule", Factory: NewEgressProxyRuleResource},
			{TypeName: "alicloud_epg_egress_proxy_gateway", Factory: NewEgressProxyGatewayResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_epg_egress_proxy_configurations", Factory: NewEgressProxyConfigurationsDataSource},
			{TypeName: "alicloud_epg_egress_proxy_rule_groups", Factory: NewEgressProxyRuleGroupsDataSource},
			{TypeName: "alicloud_epg_egress_proxy_gateways", Factory: NewEgressProxyGatewaysDataSource},
		},
	}
}
