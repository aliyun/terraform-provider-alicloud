---
subcategory: "Anti-DDoS Pro (DdosCoo)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ddoscoo_instances"
sidebar_current: "docs-alicloud-datasource-ddoscoo-instances"
description: |-
  Provides a list of BGP-Line Anti-DDoS Pro(DdosCoo) instances to the user.
---

# alicloud_ddoscoo_instances

This data source provides the BGP-Line Anti-DDoS Pro(DdosCoo) instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.39.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_ddoscoo_instances" "default" {
  name_regex = "tf"
}

output "instance" {
  value = data.alicloud_ddoscoo_instances.default.instances.*.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by the instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of instance names.
* `instances` - A list of apis.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The instance's id.
* `name` - (String) The instance's remark.
* `base_bandwidth` - (Int) The instance's base defend bandwidth.
* `bandwidth` - (Int) The instance's elastic defend bandwidth.
* `service_bandwidth` - (Int) The instance's business bandwidth.
* `port_count` - (Int) The instance's count of port retransmission config.
* `domain_count` - (Int) The instance's count of domain retransmission config.
* `remark` - (String) The remark of the instance.
* `ip_mode` - (String) The ip mode of the instance.
* `debt_status` - (Int) The debt status of the instance.
* `edition` - (Int) The edition of the instance.
* `ip_version` - (String) The ip version of the instance.
* `status` - (Int) The status of the instance.
* `enabled` - (Int) The enabled of the instance.
* `expire_time` - (Int) The expiry time of the instance.
* `create_time` - (Int) The creation time of the instance.
