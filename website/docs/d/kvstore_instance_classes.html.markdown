---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_instance_classes"
description: |-
  Provides a list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance classes info.
---

# alicloud_kvstore_instance_classes

This data source provides the Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance classes resource available info of Alibaba Cloud.

-> **NOTE:** Available since v1.49.0.

## Example Usage

```terraform
data "alicloud_zones" "resources" {
  available_resource_creation = "KVStore"
}

data "alicloud_kvstore_instance_classes" "resources" {
  zone_id              = "${data.alicloud_zones.resources.zones.0.id}"
  instance_charge_type = "PrePaid"
  engine               = "Redis"
  engine_version       = "5.0"
  capacity             = 1024
  output_file          = "./classes.txt"
}

output "first_kvstore_instance_class" {
  value = "${data.alicloud_kvstore_instance_classes.resources.instance_classes}"
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, String) The Zone to launch the Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance.
* `instance_charge_type` - (Optional, String) Filter the results by charge type. Valid values: `PrePaid` and `PostPaid`. Default to `PrePaid`.
* `engine` - (Optional, String) Database type. Options are `Redis`, `Memcache`. Default to `Redis`.
* `engine_version` - (Optional, String) Database version required by the user. Value options of Redis can refer to the latest docs [detail info](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-createinstance-redis) `EngineVersion`. Value of Memcache should be empty.
* `architecture` - (Optional, String) The Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance system architecture required by the user. Valid values: `standard`, `cluster` and `rwsplit`.
* `performance_type` - (Optional, Deprecated, String) It has been deprecated from 1.68.0. Valid values: `standard_performance_type`, `enhance_performance_type`.
* `storage_type` - (Optional, Deprecated, String) It has been deprecated from 1.68.0. Valid values: `inmemory`, `hybrid`.
* `node_type` - (Optional, String) The Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance node type required by the user. Valid values: `double`, `single`, `readone`, `readthree` and `readfive`.
* `package_type` - (Optional, Deprecated, String) It has been deprecated from 1.68.0. Valid values: `standard`, `customized`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform apply`).
* `edition_type` - (Optional, String, Available since v1.68.0) The Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance edition type required by the user. Valid values: `Community` and `Enterprise`.
* `series_type` - (Optional, String, Available since v1.68.0) The Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance series type required by the user. Valid values: `enhanced_performance_type` and `hybrid_storage`.
* `shard_number` - (Optional, Int, Available since v1.68.0) The number of shard.Valid values: `1`, `2`, `4`, `8`, `16`, `32`, `64`, `128`, `256`.
* `capacity` - (Optional, Int, Available since v2.9.0) The memory capacity of the instance class, in MB. It must be greater than `0`. Only the instance classes whose reported capacity matches this value are returned; classes without a reported capacity are excluded when this is set.
* `sorted_by` - (Optional, String) The field used to sort the returned instance classes. Valid values: `Price`.
* `product_type` - (Optional, String, Available since v1.130.0) The type of the service. Supported values:
  - `Local`: a Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance with a local disk.
  - `Tair_rdb`: an in-memory Tair (Redis OSS-Compatible) instance of the cloud-native edition.
  - `Tair_scm`: a Tair (Redis OSS-Compatible) instance with persistent memory.
  - `Tair_essd`: a disk-based Tair (Redis OSS-Compatible) instance.
  - `OnECS`: a Tair (Redis OSS-Compatible) And Memcache (KVStore) Instance with a standard disk. This type is available only on the Alibaba Cloud China site.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instance_classes` - (List) A list of KVStore available instance classes.
* `classes` - (List) A list of KVStore available instance classes. When `sorted_by` is not set, the list keeps the order of `instance_classes`; when `sorted_by` is `Price`, the list is sorted by price and `instance_classes` is ordered the same way. See [`classes`](#classes) below.

---

### `classes`

The classes supports the following attributes:

* `instance_class` - (String) KVStore available instance class.
* `capacity` - (Int, Available since v2.9.0) The memory capacity of the instance class, in MB. It is `0` when the API does not report a capacity for the class; those classes are excluded when the `capacity` argument is set.
* `price` - (String) The price of the instance class. It is returned only when `sorted_by` is `Price`.
