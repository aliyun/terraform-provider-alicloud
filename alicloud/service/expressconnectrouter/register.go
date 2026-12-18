package expressconnectrouter

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage registers the ExpressConnectRouter product's SDKv2 and
// Framework resources and data sources that live in this product subpackage.
// New types use the Framework (Resources); the existing siblings remain on
// SDKv2 (SDKResources). The mux server serves both in one protocol v5 server.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "ExpressConnectRouter",
		Category: "Express Connect Router",
		Resources: []conns.Resource{
			{TypeName: "alicloud_express_connect_router_route_map_association", Factory: NewRouteMapAssociationResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_express_connect_router_route_map_associations", Factory: NewRouteMapAssociationsDataSource},
		},
		SDKResources: []conns.SDKResource{
			{TypeName: "alicloud_express_connect_router_express_connect_router", Factory: ResourceExpressConnectRouter},
			{TypeName: "alicloud_express_connect_router_grant_association", Factory: ResourceGrantAssociation},
			{TypeName: "alicloud_express_connect_router_tr_association", Factory: ResourceTRAssociation},
			{TypeName: "alicloud_express_connect_router_vbr_child_instance", Factory: ResourceVbrChildInstance},
			{TypeName: "alicloud_express_connect_router_vpc_association", Factory: ResourceVpcAssociation},
		},
		SDKDataSources: []conns.SDKDataSource{
			{TypeName: "alicloud_express_connect_router_express_connect_routers", Factory: DataSourceExpressConnectRouters},
			{TypeName: "alicloud_express_connect_router_grant_associations", Factory: DataSourceGrantAssociations},
			{TypeName: "alicloud_express_connect_router_tr_associations", Factory: DataSourceTRAssociations},
			{TypeName: "alicloud_express_connect_router_vbr_child_instances", Factory: DataSourceVbrChildInstances},
			{TypeName: "alicloud_express_connect_router_vpc_associations", Factory: DataSourceVpcAssociations},
		},
	}
}
