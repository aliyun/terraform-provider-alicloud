---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_real_time_log_deliveries"
sidebar_current: "docs-alicloud-datasource-cdn-real-time-log-deliveries"
description: |-
  Provides a list of Cdn Real Time Log Deliveries to the user.
---

# alicloud_cdn_real_time_log_deliveries

This data source provides the Cdn Real Time Log Deliveries of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cdn_real_time_log_deliveries" "example" {
  domain = "example_value"
}
output "cdn_real_time_log_delivery_1" {
  value = data.alicloud_cdn_real_time_log_deliveries.example.deliveries.0.id
}

```

## Argument Reference

The following arguments are supported:

* `domain` - (Required, String) The domain name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the real-time log delivery feature. Valid Values: `online` and `offline`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `deliveries` - A list of Cdn Real Time Log Deliveries.

---

### `deliveries`

The deliveries supports the following attributes:

* `domain` - (String) Real-Time Log Service Domain.
* `id` - (String) The ID of the Real Time Log Delivery.
* `logstore` - (String) The name of the Logstore that collects log data from Alibaba Cloud Content Delivery Network (CDN) in real time.
* `project` - (String) The name of the Log Service project that is used for real-time log delivery.
* `sls_region` - (String) The region where the Log Service project is deployed.
* `status` -(String) The status of the real-time log delivery feature. Valid Values: `online` and `offline`.
