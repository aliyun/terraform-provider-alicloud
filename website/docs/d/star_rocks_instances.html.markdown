---
subcategory: "Star Rocks"
layout: "alicloud"
page_title: "Alicloud: alicloud_star_rocks_instances"
description: |-
  Provides a list of Star Rocks Instances to the user.
---

# alicloud_star_rocks_instances

This data source provides the Star Rocks Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The instances are read through the server-side `PageNumber` pagination and returned as a single list, so the page size is not exposed.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_star_rocks_instances" "ids" {}

output "star_rocks_instance_ids" {
  value = data.alicloud_star_rocks_instances.ids.ids
}

data "alicloud_star_rocks_instances" "nameRegex" {
  name_regex = "^${var.name}$"
}

output "star_rocks_instance_names" {
  value = data.alicloud_star_rocks_instances.nameRegex.names
}
```

Filter by status, resource group and tags

```terraform
data "alicloud_star_rocks_instances" "filtered" {
  status            = "running"
  resource_group_id = "rg-acfmxxxxx"
  tags = {
    Created = "TF"
  }
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs to filter results. An explicitly empty list applies no ID restriction, keeps `ids` empty in state, and returns every instance that matches the other filters. When omitted, every matching instance is returned and this attribute lists the matched IDs.
* `name_regex` - (Optional, String) A regex string to filter results by instance name. The filter is applied on the provider side after all pages are read.
* `name` - (Optional, String) The instance name that the server uses to filter instances. The value is sent to the server as the `InstanceName` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `status` - (Optional, String) The instance statuses that the server uses to filter instances, e.g. `running`. Multiple statuses are separated by commas, e.g. `running,creating`, matching the `InstanceStatus` parameter semantics. The value is sent to the server as the `InstanceStatus` parameter and is also applied on the provider side with the same comma-separated semantics, so a server that ignores the parameter cannot widen the result.
* `resource_group_id` - (Optional, String) The ID of the resource group that the instances belong to. The value is sent to the server as the `ResourceGroupId` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `tags` - (Optional, Map) A map of tags assigned to the instances. An instance must carry every configured tag to be returned. The values are sent to the server as the `Tag` parameter and are also applied on the provider side, so a server that ignores the parameter cannot widen the result.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, derived from the filters so that it stays stable across refreshes.
* `ids` - (Optional) A list of instance IDs that match the filters.
* `names` - (List) A list of instance names that match the configured filters.
* `instances` - A list of instances that match the configured filters, sorted by instance ID. Each element contains the following attributes:
  * `instance_id` - (String) The ID of the instance.
  * `instance_name` - (String) The name of the instance.
  * `status` - (String) The status of the instance, e.g. `running`.
  * `region_id` - (String) The region ID of the instance.
  * `resource_group_id` - (String) The ID of the resource group to which the instance belongs.
  * `package_type` - (String) The package type of the instance, e.g. `official`.
  * `run_mode` - (String) The run mode of the instance, e.g. `shared_data`.
  * `pay_type` - (String) The payment type of the instance, e.g. `postPaid`.
  * `version` - (String) The major version of the instance.
  * `minor_version` - (String) The minor version of the instance.
  * `vpc_id` - (String) The ID of the VPC to which the instance belongs.
  * `architecture` - (String) The architecture of the instance.
  * `oss_location` - (String) The Object Storage Service (OSS) location used to store the data of the instance.
  * `maintainable_period` - (String) The maintainable period of the instance.
  * `kms_key_id` - (String) The ID of the Key Management Service (KMS) key used to encrypt the instance.
  * `create_time` - (Int) The creation time of the instance, in epoch milliseconds.
  * `expire_time` - (Int) The expiration time of the instance, in epoch milliseconds.
  * `running_time` - (Int) The running time of the instance, in seconds.
  * `encrypted` - (Bool) Whether the instance is encrypted.
  * `enable_ssl` - (Bool) Whether SSL is enabled for the instance.
  * `enable_auto_minor_version_upgrade` - (Bool) Whether automatic minor version upgrades are enabled for the instance.
  * `enable_multi_az` - (Bool) Whether multi-AZ is enabled for the instance.
  * `compute_free` - (Bool) Whether the compute-free tier is enabled for the instance.
  * `vswitches` - A list of vSwitches attached to the instance. Each element contains:
    * `zone_id` - (String) The ID of the zone of the vSwitch.
    * `vswitch_id` - (String) The ID of the vSwitch.
    * `primary` - (Bool) Whether the vSwitch is the primary one of the zone.
  * `tags` - A list of tags assigned to the instance. Each element contains:
    * `key` - (String) The tag key.
    * `value` - (String) The tag value.
