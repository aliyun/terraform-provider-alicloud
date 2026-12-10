---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_server_certificates"
sidebar_current: "docs-alicloud-datasource-slb-server-certificates"
description: |-
    Provides a list of slb server certificates.
---
# alicloud_slb_server_certificates

This data source provides the server certificate list.

-> **NOTE:** Available since v1.21.0.

## Example Usage

```terraform
data "alicloud_slb_server_certificates" "sample_ds" {
}

output "first_slb_server_certificate_id" {
  value = "${data.alicloud_slb_server_certificates.sample_ds.certificates.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of server certificates IDs to filter results.
* `name_regex` - (Optional, String) A regex string to filter results by server certificate name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available in 1.58.0+) The Id of resource group which the slb server certificates belongs.
* `tags` - (Optional, Map, Available in v1.66.0+) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of SLB server certificates IDs.
* `names` - (List) A list of SLB server certificates names.
* `certificates` - A list of SLB server certificates.

---

### `certificates`

The certificates supports the following attributes:

* `id` - (String) Server certificate ID.
* `name` - (String) Server certificate name.
* `fingerprint` - (String) Server certificate fingerprint.
* `common_name` - (String) Server certificate common name.
* `subject_alternative_names` - (List) Server certificate subject alternative name list.
* `expired_time` - (String) Server certificate expired time.
* `expired_timestamp` - (Int) Server certificate expired timestamp.
* `created_time` - (String) Server certificate created time.
* `created_timestamp` - (Int) Server certificate created timestamp.
* `alicloud_certificate_id` - (String) Id of server certificate issued by alibaba cloud.
* `alicloud_certificate_name`- (String) Name of server certificate issued by alibaba cloud.
* `is_alicloud_certificate`- (Bool) Is server certificate issued by alibaba cloud or not.
* `resource_group_id` - (Optional, String) The Id of resource group which the slb server certificates belongs.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
