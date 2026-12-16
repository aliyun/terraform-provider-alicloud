---
subcategory: "HSM"
layout: "alicloud"
page_title: "Alicloud: alicloud_hsm_instances"
description: |-
  Provides a list of purchased HSM instances in one region according to the specified filters.
---

# alicloud_hsm_instances

This data source provides a list of purchased HSM (Hardware Security Module, also known as CipherHub / 数据加密服务) instances available in the current region of an Alicloud account.

-> **NOTE:** Available since v2.7.0. The HSM control-plane APIs use API version 2023-11-13.

## Example Usage

```terraform
data "alicloud_hsm_instances" "default" {
  tenant_isolation_type = "vsm"
}

output "instance_ids" {
  value = data.alicloud_hsm_instances.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance ids to filter by. Empty means all instances in the region.
* `kms_instance_id` - (Optional, String) The id of the KMS instance to filter by. When set, only the HSM instances bound to that KMS instance are listed.
* `tenant_isolation_type` - (Optional, String) The tenant isolation type to filter by: `vsm` or `hostedHsm`.
* `output_file` - (Optional, String) The name of the file that saves the collection of instances after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The ID of the data source. It is a hash of the matched instance ids.
* `ids` - The list of matched instance ids, sorted by instance id.
* `instances` - The list of matched instances, sorted by instance id. Each element contains the following attributes:
  * `instance_id` - The id of the HSM instance.
  * `remark` - The remark of the HSM instance.
  * `region_id` - The region the instance belongs to.
  * `zone_id` - The zone the instance belongs to.
  * `vendor` - The vendor of the instance.
  * `device_type` - The device type of the instance.
  * `pqc_enabled` - Whether the post-quantum cryptography feature is enabled.
  * `tps_enabled` - Whether the TPS feature is enabled.
  * `tenant_isolation_type` - The tenant isolation type of the instance: `vsm` or `hostedHsm`.
  * `order_id` - The id of the purchase order.
  * `is_trial` - Whether the instance is a trial instance.
  * `vpc_id` - The id of the VPC the instance belongs to.
  * `vswitch_id` - The id of the vSwitch the instance belongs to.
  * `ip` - The IP address of the instance.
  * `whitelist` - The IP whitelist of the instance.
  * `create_time` - The purchase time of the instance in milliseconds since the epoch.
  * `expire_time` - The expiry time of the instance in milliseconds since the epoch.
  * `cluster_id` - The id of the cluster the instance is deployed in.
  * `cluster_name` - The name of the cluster the instance is deployed in.
  * `master` - Whether the instance is the master node of the cluster.
  * `status` - The status of the instance.
  * `kms_instance_id` - The id of the KMS instance the instance is bound to.
