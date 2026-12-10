---
subcategory: "Service Catalog"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_catalog_portfolios"
sidebar_current: "docs-alicloud-datasource-service_catalog-portfolios"
description: |-
  Provides a list of Service Catalog Portfolio owned by an Alibaba Cloud account.
---

# alicloud_service_catalog_portfolios

This data source provides Service Catalog Portfolio available to the user.[What is Portfolio](https://www.alibabacloud.com/help/en/service-catalog/developer-reference/api-servicecatalog-2021-09-01-createportfolio)

-> **NOTE:** Available since v1.204.0+

## Example Usage

```terraform
data "alicloud_service_catalog_portfolios" "default" {
  ids        = ["${alicloud_service_catalog_portfolio.default.id}"]
  name_regex = alicloud_service_catalog_portfolio.default.name
}

output "alicloud_service_catalog_portfolio_example_id" {
  value = data.alicloud_service_catalog_portfolios.default.portfolios.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Portfolio IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `scope` - (Optional, String) The query scope. Valid values: `Local`(default), `Import`, `All`.
* `sort_by` - (Optional, String) The field that is used to sort the queried data. The value is fixed as CreateTime, which specifies the creation time of product portfolios. Valid values: `CreateTime`.
* `sort_order` - (Optional, String) The order in which you want to sort the queried data. Valid values: `Asc`, `Desc`.
* `product_id` - (Optional, String) The ID of the product.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Portfolio IDs.
* `names` - (List) A list of name of Portfolios.
* `portfolios` - A list of Portfolio Entries.

---

### `portfolios`

The portfolios supports the following attributes:

* `create_time` - (String) The creation time of the portfolio
* `description` - (String) The description of the portfolio
* `portfolio_arn` - (String) The ARN of the portfolio
* `id` - (String) The ID of the portfolio
* `portfolio_id` - (String) The ID of the portfolio
* `portfolio_name` - (String) The name of the portfolio
* `provider_name` - (String) The provider name of the portfolio
