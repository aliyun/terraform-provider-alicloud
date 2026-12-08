---
subcategory: "Data Works"
layout: "alicloud"
page_title: "Alicloud: alicloud_dataworks_service"
sidebar_current: "docs-alicloud-datasource-dataworks-service"
description: |-
  Provides a datasource to open the DataWorks service automatically.
---

# alicloud_dataworks_service

Using this data source can open DataWorks service automatically. If the service has been opened, it will return opened.

-> **NOTE:** Available since v1.118.0. This is the legacy name of the data source. Before the version 1.141.0, the data source is named as `alicloud_dataworks_service`, and it has been renamed as `alicloud_data_works_service`. The legacy name is kept as an alias for backward compatibility, and they share the same schema.

For information about DataWorks and how to use it, see [What is DataWorks](https://www.alibabacloud.com/help/en/product/72772.htm).

## Example Usage

```terraform
data "alicloud_dataworks_service" "open" {
  enable = "On"
}
```

## Argument Reference

The following arguments are supported:

* `enable` - (Optional, String) Setting the value to `On` to enable the service. If has been enabled, return the result. Valid values: `On` or `Off`. Default to `Off`.

  -> **NOTE:** Setting `enable = "On"` to open the DataWorks service that means you have read and agreed the [DataWorks Terms of Service](https://help.aliyun.com/document_detail/131538.html). The service can not closed once it is opened.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `status` - (String) The current service enable status.
