---
subcategory: "Anti-DDoS Pro (DdosBgp)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ddosbgp_instances"
sidebar_current: "docs-alicloud-datasource-ddoscoo-instances"
description: |-
  Provides a list of Anti-DDoS Advanced(Ddosbgp) instances available to the user.
---

# alicloud_ddosbgp_instances

This data source provides a list of Anti-DDoS Advanced instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.183.0+ .

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

variable "name" {
  default = "tf-example"
}

resource "alicloud_ddosbgp_instance" "instance" {
  name             = var.name
  base_bandwidth   = 20
  bandwidth        = -1
  ip_count         = 100
  ip_type          = "IPv4"
  normal_bandwidth = 100
  type             = "Enterprise"
}

data "alicloud_ddosbgp_instances" "instance" {
  name_regex = "ddosbgp"
}

output "instance" {
  value = data.alicloud_ddosbgp_instances.instance.*.id
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by the instance name.
* `ids` - (Optional, Computed, List) A list of instance IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance IDs.
* `names` - (List) A list of instance names.
* `instances` - A list of apis.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The instance's id.
* `name` - (String) The instance's remark.
* `type` - (String) The instance's type.
* `region` - (String) The instance's region.
* `base_bandwidth` - (Int) The instance's base defend bandwidth.
* `bandwidth` - (Int) The instance's elastic defend bandwidth.
* `ip_type` - (String) The instance's IP version.
* `ip_count` - (Int) The instance's count of ip config.
* `normal_bandwidth` - (Int) Normal defend bandwidth of the instance. The unit is Gbps.
