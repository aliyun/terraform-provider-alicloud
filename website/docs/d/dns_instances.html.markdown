---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_instances"
sidebar_current: "docs-alicloud-datasource-dns-instances"
description: |-
    Provides a list of instances available to the DNS.
---

# alicloud_dns_instances

-> **DEPRECATED:**  This resource has been renamed to [alicloud_alidns_instances](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/alidns_instances) from version 1.95.0.

This data source provides a list of DNS instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:**  Available in 1.84.0+.

## Example Usage

```terraform
data "alicloud_dns_instances" "example" {
  ids = ["dns-cn-oew1npk****"]
}
output "first_instance_id" {
  value = "${data.alicloud_dns_instances.example.instances.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs.
* `domain_type` - (Optional, String) The type of the domain name.
* `lang` - (Optional, String) The language of the user.
* `user_client_ip` - (Optional, String) The IP address of the user client.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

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
* `domain` - (String) The domain name bound to the instance.
* `instance_id` - (String) Id of the instance resource.
* `payment_type` - (String) The billing method of the instance.
* `version_code` - (String) Paid package version.
* `version_name` - (String) Paid package version name.
