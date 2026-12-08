---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_service"
sidebar_current: "docs-alicloud-datasource-cdn-service"
description: |-
  Provides a datasource to open the CDN service automatically.
---

# alicloud_cdn_service

Using this data source can enable CDN service automatically. If the service has been enabled, it will return `Opened`.

For information about CDN and how to use it, see [What is CDN](https://www.alibabacloud.com/help/product/27099.htm).

-> **NOTE:** Available since v1.98.0.

## Example Usage

```terraform
data "alicloud_cdn_service" "open" {
  enable               = "On"
  internet_charge_type = "PayByTraffic"
}
```

## Argument Reference

The following arguments are supported:

* `enable` - (Optional, String) Setting the value to `On` to enable the service. If has been enabled, return the result. Default value: `Off`. Valid values: `On`, `Off`.
* `internet_charge_type` - (Optional, String) The billing method used when this data source opens the CDN service. Valid values: `PayByTraffic` and `PayByBandwidth`. Defaults to `PayByTraffic`.
It is required when `enable` is `On`. It only takes effect when the service is opened; this data source never changes the billing method of an already opened service. To change the billing method of an opened service, use the CDN console or the `ModifyCdnService` API instead.

-> **NOTE:** Setting `enable = "On"` to open the CDN service that means you have read and agreed the [CDN Terms of Service](https://help.aliyun.com/document_detail/27110.html). The service can not closed once it is opened.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `status` - (String) The current service enable status.
* `internet_charge_type` - (String) The current billing method of the opened service, read back from the CDN service.
* `opening_time` - (String) The time when the CDN service was activated. The time follows the ISO 8601 standard in the yyyy-MM-ddThh:mmZ format.
* `changing_charge_type` -  (String) The metering method for the next cycle.
* `changing_affect_time` - (String) The time when the metering method for the next cycle takes effect. The time is displayed in GMT.
