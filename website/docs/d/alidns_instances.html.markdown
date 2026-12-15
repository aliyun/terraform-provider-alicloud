---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_alidns_instances"
sidebar_current: "docs-alicloud-datasource-alidns-instances"
description: |-
    Provides a list of instances available to the Alidns.
---

# alicloud_alidns_instances

This data source provides a list of Alidns instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.95.0.

## Example Usage

```terraform
data "alicloud_alidns_instances" "example" {
  ids = ["dns-cn-oew1npk****"]
}
output "first_instance_id" {
  value = "${data.alicloud_alidns_instances.example.instances.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs.
* `lang` - (Optional, String) Language.
* `user_client_ip` - (Optional, String) The IP address of the client.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `domain_type` - (Optional, String, Available in 1.124.1+) The type of the domain. Supported values:
  - `PUBLIC`: Authoritative hosted domain (default).
  - `CACHE`: Authoritative proxy domain.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance IDs.
* `instances` - A list of instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) Id of the instance.
* `domain_numbers` - (String) Number of domain names bound.
* `dns_security` - (String) DNS security level.
* `instance_id` - (String) Id of the instance resource.
* `version_code` - (String) Paid package version.
* `version_name` - (String) Paid package version name.
* `domain` - (String, Available in 1.124.1+) The domain name.
* `payment_type` - (String, Available in 1.124.1+) The payment type of alidns instance.
