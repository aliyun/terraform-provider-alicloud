---
subcategory: "MongoDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_mongodb_instances"
description: |-
  Provides a list of MongoDB Instances to the user.
---

# alicloud_mongodb_instances

This data source provides the MongoDB Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.13.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_mongodb_zones" "default" {
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_mongodb_zones.default.zones.0.id
}

data "alicloud_security_groups" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_mongodb_instance" "default" {
  engine_version      = "4.4"
  db_instance_class   = "mdb.shard.2x.xlarge.d"
  db_instance_storage = 20
  vswitch_id          = data.alicloud_vswitches.default.ids.0
  name                = var.name
  tags = {
    Created = "TF"
    For     = "Instance"
  }
}

data "alicloud_mongodb_instances" "ids" {
  ids = [alicloud_mongodb_instance.default.id]
}

output "mongodb_instances_id_0" {
  value = data.alicloud_mongodb_instances.ids.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List, Available since v1.53.0) A list of Instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Instance name.
* `instance_type` - (Optional, String) The instance architecture. Default value: `replicate`. Valid values: `replicate`, `sharding`.
* `instance_class` - (Optional, String) The instance type.
* `availability_zone` - (Optional, String) The zone ID.
* `status` - (Optional, String, Available since v1.271.0) The instance status.
* `tags` - (Optional, Map, Available since v1.66.0) A mapping of tags to assign to the resource.
* `enable_details` - (Optional, Bool, Available since v1.271.0) Whether to query the detailed list of resource attributes. Default value: `false`.
* `output_file` - (Optional, String) The name of file that can save the collection of instances after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List, Available since v1.42.0) A list of Instance names.
* `instances` -  A list of Instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The instance ID.
* `engine` - (String) The database engine.
* `engine_version` - (String) The database engine version.
* `instance_type` - (String) The instance architecture.
* `instance_class` - (String) The instance type.
* `storage` - (Int) The storage space of the instance.
* `network_type` - (String) The network type of the instance.
* `availability_zone` - (String) The zone ID of the instance.
* `name` - (String) The name of the instance.
* `charge_type` - (String) The billing method of the instance.
* `replication` - (String) The number of nodes in the instance.
* `lock_mode` - (String) The lock status of the instance.
* `region_id` - (String) The region ID of the instance.
* `creation_time` - (String) The time when the instance was created.
* `expiration_time` - (String) The time when the instance expires.
* `status` - (String) The instance status.
* `tags` - (Map, Available since v1.66.0) The details of the resource tags.
* `mongos` - The mongo nodes of the instance.

  -> **NOTE:** `mongos` takes effect only if `instance_type` is set to `sharding`.

* `shards` - The information of the shard node.

  -> **NOTE:** `shards` takes effect only if `instance_type` is set to `sharding`.

* `restore_ranges` - (Available since v1.271.0) A list of time ranges available for point-in-time recovery.

  -> **NOTE:** `restore_ranges` takes effect only if `enable_details` is set to `true`.

---

### `instances-mongos`

The mongos supports the following attributes:

* `node_id` - (String) The ID of the Mongos node.
* `class` - (String) The instance type of the Mongos node.
* `description` - (String) The description of the Mongos node.

---

### `instances-shards`

The shards supports the following attributes:

* `node_id` - (String) The ID of the shard node.
* `class` - (String) The instance type of the shard node.
* `storage` - (Int) The storage space of the shard node.
* `description` - (String) The description of the shard node.

---

### `instances-restore_ranges`

The restore_ranges supports the following attributes:

* `restore_type` - (String) The restoration method.
* `restore_begin_time` - (String) The beginning of the recoverable time range.
* `restore_end_time` - (String) The end of the recoverable time range.
