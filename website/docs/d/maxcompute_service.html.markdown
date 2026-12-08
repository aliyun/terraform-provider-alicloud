---
subcategory: "Max Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_maxcompute_service"
sidebar_current: "docs-alicloud-datasource-maxcompute-service"
description: |-
    Provides a datasource to open the Maxcompute service automatically.
---

# alicloud_maxcompute_service

-> **NOTE:** When you open MaxCompute service, you'd better open [DataWorks service](https://www.alibabacloud.com/help/en/product/72772.htm) as well.

Using this data source can open Maxcompute service automatically. If the service has been opened, it will return opened.

For information about Maxcompute and how to use it, see [What is Maxcompute](https://www.alibabacloud.com/help/en/product/27797.htm).

-> **NOTE:** Available since v1.117.0

-> **DEPRECATED:** This datasource has been deprecated since provider version v1.228.0. Please use the resource `alicloud_max_compute_quota` instead.

~> **NOTE:** The `OpenMaxComputeService` API this datasource relied on has been decommissioned, so this datasource can no longer activate the MaxCompute service. Setting `enable = "On"` now only checks whether the service has been activated in the current region: it returns `Opened` when activated, and reports an error otherwise. Please activate MaxCompute in the [Alibaba Cloud console](https://www.alibabacloud.com/help/en/maxcompute/getting-started/activate-maxcompute-and-dataworks) instead.

## Example Usage

```terraform
data "alicloud_maxcompute_service" "open" {
  enable = "On"
}
```

## Argument Reference

The following arguments are supported:

* `enable` - (Optional, String) Setting the value to `On` to enable the service. If has been enabled, return the result. Valid values: `On` or `Off`. Default to `Off`.

  -> **NOTE:** Setting `enable = "On"` to open the Maxcompute service that means you have read and agreed the [Maxcompute Terms of Service](https://www.alibabacloud.com/help/en/doc-detail/98605.html). The service can not closed once it is opened.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `status` - (String) The current service enable status.
