---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_service"
sidebar_current: "docs-alicloud-datasource-nas-service"
description: |-
    Provides a datasource to open the NAS service automatically.
---

# alicloud_nas_service

Using this data source can enable NAS service automatically. If the service has been enabled, it will return `Opened`.

For information about NAS and how to use it, see [What is NAS](https://www.alibabacloud.com/help/product/27516.htm).

-> **NOTE:** Available since v1.97.0+

## Example Usage

```terraform
data "alicloud_nas_service" "open" {
  enable = "On"
}
```

## Argument Reference

The following arguments are supported:

* `enable` - (Optional, String) Setting the value to `On` to enable the service. If has been enabled, return the result. Valid values: `On` or `Off`. Default to `Off`.

  -> **NOTE:** Setting `enable = "On"` to open the NAS service that means you have read and agreed the [NAS Terms of Service](https://www.alibabacloud.com/help/en/scu/latest/overview-of-scu). The service can not closed once it is opened.

  -> **NOTE:** With legacy signing, `OpenNASService` uses the public activation endpoint even if a regional NAS endpoint is configured. When NAS uses V4 signing, set `endpoints.nas` to your EO activation endpoint.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `status` - (String) The current service enable status.
