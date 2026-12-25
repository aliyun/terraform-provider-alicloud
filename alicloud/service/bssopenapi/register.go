package bssopenapi

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"
)

// ServicePackage is a placeholder for the bssopenapi service; declarations move here when the product adopts the split layout.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "BssOpenApi",
		Category: "BSS OpenAPI",
		SDKDataSources: []conns.SDKDataSource{
			{
				TypeName: "alicloud_bss_open_api_products",
				Factory:  DataSourceProducts,
			},
			{
				TypeName: "alicloud_bss_open_api_pricing_modules",
				Factory:  DataSourcePricingModules,
			},
		},
		Resources: []conns.Resource{
			{
				TypeName: "alicloud_bss_open_api_report_definition",
				Factory:  NewBssOpenApiReportDefinitionResource,
			},
			{
				TypeName: "alicloud_bss_open_api_fund_account_alarm",
				Factory:  NewBssOpenApiFundAccountAlarmResource,
			},
		},
		DataSources: []conns.DataSource{
			{
				TypeName: "alicloud_bss_open_api_report_definitions",
				Factory:  NewBssOpenApiReportDefinitionsDataSource,
			},
			{
				TypeName: "alicloud_bss_open_api_fund_account_alarm",
				Factory:  NewBssOpenApiFundAccountAlarmDataSource,
			},
			{
				TypeName: "alicloud_bss_open_api_account_bill",
				Factory:  NewBssOpenApiAccountBillDataSource,
			},
			{
				TypeName: "alicloud_bss_open_api_instance_bill",
				Factory:  NewBssOpenApiInstanceBillDataSource,
			},
		},
	}
}
