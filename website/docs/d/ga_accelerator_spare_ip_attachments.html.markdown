---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_accelerator_spare_ip_attachments"
sidebar_current: "docs-alicloud-datasource-ga-accelerator-spare-ip-attachments"
description: |-
  Provides a list of Ga Accelerator Spare Ip Attachments to the user.
---

# alicloud_ga_accelerator_spare_ip_attachments

This data source provides the Ga Accelerator Spare Ip Attachments of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.167.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_accelerator_spare_ip_attachments" "ids" {
  accelerator_id = "example_value"
  ids            = ["example_value-1", "example_value-2"]
}
output "ga_accelerator_spare_ip_attachment_id_1" {
  value = data.alicloud_ga_accelerator_spare_ip_attachments.ids.attachments.0.id
}
```

## Argument Reference

The following arguments are supported:

* `accelerator_id` - (Required, String) The ID of the global acceleration instance.
* `ids` - (Optional, Computed, List)  A list of Accelerator Spare Ip Attachment IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the standby CNAME IP address. Valid values: `active`, `inuse`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `attachments` - A list of Ga Accelerator Spare Ip Attachments.

---

### `attachments`

The attachments supports the following attributes:

* `accelerator_id` - (String) The ID of the global acceleration instance.
* `id` - (String) The ID of the Accelerator Spare Ip Attachment.
* `spare_ip` - (String) The standby IP address of CNAME. When the acceleration area is abnormal, the traffic is switched to the standby IP address.
* `status` - (String) The status of the standby CNAME IP address. Valid values: `active`, `inuse`.
