---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_ca_certificates"
sidebar_current: "docs-alicloud-datasource-slb-ca-certificates"
description: |-
    Provides a list of slb CA certificates.
---
# alicloud_slb_ca_certificates

This data source provides the CA certificate list.

-> **NOTE:** Available since v1.22.0.

## Example Usage

```terraform
data "alicloud_slb_ca_certificates" "sample_ds" {
}

output "first_slb_ca_certificate_id" {
  value = "${data.alicloud_slb_ca_certificates.sample_ds.certificates.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of ca certificates IDs to filter results.
* `name_regex` - (Optional, String) A regex string to filter results by ca certificate name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available in 1.60.0+) The Id of resource group which ca certificates belongs.
* `tags` - (Optional, Map, Available in v1.66.0+) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of SLB ca certificates IDs.
* `names` - (List) A list of SLB ca certificates names.
* `certificates` - A list of SLB ca certificates.

---

### `certificates`

The certificates supports the following attributes:

* `id` - (String) CA certificate ID.
* `ca_certificate_name` - (String, Available in v1.123.1+) CA certificate name.
* `fingerprint` - (String) CA certificate fingerprint.
* `common_name` - (String) CA certificate common name.
* `expired_time` - (String) CA certificate expired time.
* `expired_timestamp` - (Int) CA certificate expired timestamp.
* `created_timestamp` - (Int) CA certificate created timestamp.
* `resource_group_id` - (String) The resource group Id of CA certificate.
* `tags` - (Map, Available in v1.66.0+) A mapping of tags to assign to the resource.
* `ca_certificate_id` - (String, Available in v1.123.1+) CA certificate ID.
* `name` - (String) The name of the CA certificate. It is the same as `ca_certificate_name`.
