---
subcategory: "PolarDB-X"
layout: "alicloud"
page_title: "Alicloud: alicloud_drds_polardbx_instance"
description: |-
  Provides a Alicloud Distributed Relational Database Service (DRDS) Polardbx Instance resource.
---

# alicloud_drds_polardbx_instance

Provides a Distributed Relational Database Service (DRDS) Polardbx Instance resource.

PolarDB-X Database Instance.

For information about Distributed Relational Database Service (DRDS) Polardbx Instance and how to use it, see [What is Polardbx Instance](https://www.alibabacloud.com/help/en/polardb/polardb-for-xscale/api-createdbinstance-1).

-> **NOTE:** Available since v1.211.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_drds_polardbx_instance&exampleId=fbf375da-c462-25f1-a343-5a1971bc805bcf3c5f9b&activeTab=example&spm=docs.r.drds_polardbx_instance.0.fbf375dac4&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}
provider "alicloud" {
  region = "ap-southeast-1"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "example" {
  vpc_name = var.name
}
resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_zones.default.zones.0.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name

  timeouts {
    delete = "45m"
  }
}
resource "alicloud_drds_polardbx_instance" "default" {
  topology_type  = "3azones"
  vswitch_id     = alicloud_vswitch.example.id
  primary_zone   = "ap-southeast-1a"
  cn_node_count  = "2"
  dn_class       = "mysql.n4.medium.25"
  cn_class       = "polarx.x4.medium.2e"
  dn_node_count  = "2"
  secondary_zone = "ap-southeast-1b"
  tertiary_zone  = "ap-southeast-1c"
  vpc_id         = alicloud_vpc.example.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_drds_polardbx_instance&spm=docs.r.drds_polardbx_instance.example&intl_lang=EN_US)

Prepaid Instance (available since v2.8.0)

```terraform
variable "name" {
  default = "terraform-example"
}
provider "alicloud" {
  region = "cn-beijing"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "example" {
  vpc_name = var.name
}
resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_zones.default.zones.0.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name

  timeouts {
    delete = "45m"
  }
}
resource "alicloud_drds_polardbx_instance" "prepaid" {
  topology_type = "1azone"
  vswitch_id    = alicloud_vswitch.example.id
  primary_zone  = "cn-beijing-f"
  cn_node_count = "2"
  dn_class      = "mysql.x8.large.25"
  cn_class      = "polarx.x8.large.2e"
  dn_node_count = "2"
  vpc_id        = alicloud_vpc.example.id
  pay_type      = "PREPAY"
  period        = "Month"
  used_time     = "1"
  auto_renew    = "false"
}
```

Scale Down With Specified Storage Nodes (available since v2.9.0)

To scale down an existing instance and choose the removed storage nodes explicitly, apply the resource configuration twice: first with `dn_node_count = "4"`, then change `dn_node_count` to `"2"` and set `delete_dn_ids` to the two storage node IDs to remove. Get the storage node IDs from the data node management page of the PolarDB-X console or from the `DnIdList` field returned by `DescribeStoragePoolInfo`. The IDs must be distinct, the number of IDs must equal the decrease of `dn_node_count`, and when the nodes belong to a custom storage pool, also set `storage_pool_name`. When `delete_dn_ids` is omitted, the provider keeps its original behavior of sending only the changed node counts.

The configuration below is the second apply for an existing four-node instance. Replace the default of `delete_dn_ids` with the storage node IDs of your instance. `delete_dn_ids` only takes effect when an existing instance's `dn_node_count` is decreased; applying this configuration from scratch creates a new two-node instance and keeps the list in the state without removing any node.

```terraform
variable "name" {
  default = "terraform-example"
}
variable "delete_dn_ids" {
  type        = list(string)
  description = "The storage node IDs to remove, from the PolarDB-X console or DescribeStoragePoolInfo.DnIdList."
  default     = ["pxc-xdb-example-node-a", "pxc-xdb-example-node-b"]
}
provider "alicloud" {
  region = "ap-southeast-1"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "example" {
  vpc_name = var.name
}
resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_zones.default.zones.0.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name

  timeouts {
    delete = "45m"
  }
}
resource "alicloud_drds_polardbx_instance" "default" {
  topology_type     = "3azones"
  vswitch_id        = alicloud_vswitch.example.id
  primary_zone      = "ap-southeast-1a"
  cn_node_count     = "2"
  dn_class          = "mysql.n4.medium.25"
  cn_class          = "polarx.x4.medium.2e"
  dn_node_count     = "2"
  delete_dn_ids     = var.delete_dn_ids
  storage_pool_name = "_default"
  secondary_zone    = "ap-southeast-1b"
  tertiary_zone     = "ap-southeast-1c"
  vpc_id            = alicloud_vpc.example.id
}
```

## Argument Reference

The following arguments are supported:

* `auto_renew` - (Optional, Bool, ForceNew, Available since v2.8.0) Whether to enable auto-renewal for a prepaid instance. Only valid when `pay_type` is `PREPAY`. When left unset the CreateDBInstance server default applies, which enables auto-renewal; the provider sends that default (`true`) explicitly and records it in the state, so the local view matches the instance. Set it explicitly to `false` to disable auto-renewal. For an imported or out-of-band changed prepaid instance, the Read refreshes this value from the billing view, so the state tracks the actual renewal status instead of silently planning a replacement.
* `cn_class` - (Required, String) Compute node (CN) specifications. Since v1.285.0 the field is mutable and supports in-place class change. Refer to the `CnClass` parameter in the [CreateDBInstance API reference](https://www.alibabacloud.com/help/en/polardb/polardb-for-xscale/api-createdbinstance-1) for the list of valid values.
* `cn_node_count` - (Required, Int) Number of computing nodes.
* `delete_dn_ids` - (Optional, List, Available since v2.9.0) The IDs of the storage nodes (DN) to remove when `dn_node_count` is decreased. Get the node IDs from the data node management page of the PolarDB-X console or from the `DnIdList` field returned by `DescribeStoragePoolInfo`. Each entry must be a storage node of the instance and must not be the pool's undeletable node, the entries must be distinct storage node IDs (duplicate entries are rejected before any update is sent), and the number of entries must equal the decrease of `dn_node_count`; when the nodes belong to a custom storage pool, also set `storage_pool_name`. The provider forwards the configured IDs as `DeleteDNIds` on the `UpdatePolarDBXInstanceNode` request. When `delete_dn_ids` is omitted, the provider keeps the original count-only update behavior and does not send `DeleteDNIds` or query storage pools; decreasing `dn_node_count` without a removal list is then left to the product API. These values are local configuration only: the provider does not read them back from the instance, so configure them again after importing the resource. They only take effect together with a `dn_node_count` decrease; modifying them without decreasing `dn_node_count` sends no node update and keeps the configured list in the state as-is, so update or remove it before the next scale-down.
* `description` - (Optional, String, Available since v1.268.0) Instance remarks
* `dn_class` - (Required, String) Storage node (DN) specifications. Since v1.285.0 the field is mutable and supports in-place class change. Refer to the `DnClass` parameter in the [CreateDBInstance API reference](https://www.alibabacloud.com/help/en/polardb/polardb-for-xscale/api-createdbinstance-1) for the list of valid values.
* `dn_node_count` - (Required, Int) The number of storage nodes.

  -> **NOTE:** To remove specific storage nodes when decreasing `dn_node_count`, configure `delete_dn_ids`; the provider then sends the removal list on the `UpdatePolarDBXInstanceNode` request. When `delete_dn_ids` is omitted, the provider sends only the node counts as before. The removed nodes must belong to the same storage pool; a pool keeps at least one node and its undeletable node cannot be removed. Storage node management requires a PolarDB-X version that supports it (data node management requires `V5.4.18-17066805` or later, and the storage pool feature requires kernel version `5.4.20-20250806` or later), and an instance whose data nodes use different specifications (for example after a per-node class change) cannot be scaled down by changing the node count. Removed node data is migrated asynchronously, the instance's capacity decreases, and historical backups become invalid after nodes are removed, so create a backup once the scale-down completes.
* `dn_storage_space` - (Optional, Computed, String, Available since v1.285.0) Storage space per storage node, in GB. Only applicable when `storage_type` is `cloud_auto`; leave unset for `custom_local_ssd` instances. Since v1.285.0 the field is mutable and supports in-place resize.
* `engine_version` - (Optional, ForceNew, Computed, String, Available since v1.268.0) Engine version, default 5.7. Valid values: `5.7`, `8.0`.
* `is_read_db_instance` - (Optional, Bool, Available since v1.268.0) Whether the instance is read-only.
  - `true`: Yes
  - `false`: No

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `pay_type` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The billing method of the instance. Valid values: `POSTPAY` (pay-as-you-go) and `PREPAY` (subscription). When left unset, the value is read back from the instance; for a new create this is the `POSTPAY` default. When `PREPAY` is set, both `period` and `used_time` must be specified; conversely, a plan whose `pay_type` is `POSTPAY` (or left unset) rejects `period` and `used_time` instead of silently ignoring them.

  -> **NOTE:** Destroying a `PREPAY` instance triggers an unsubscription (refund) through the BSS trade API, and the refund immediately releases the instance. Depending on the refund policy, the used portion may be non-refundable. Make sure you understand the billing implications before destroying prepaid instances. A configuration that replaces a prepaid instance (changing any ForceNew argument) must keep `period` and `used_time` set, otherwise the plan is rejected instead of destroying the old instance and failing the replacement.
* `period` - (Optional, ForceNew, String, Available since v2.8.0) The unit of the subscription duration. Valid values: `Month`, `Year`. Required when `pay_type` is `PREPAY`; only valid when `pay_type` is `PREPAY` — a plan with any other `pay_type` is rejected.

  -> **NOTE:** The DescribeDBInstanceAttribute API does not report the subscription duration of an existing instance, so `period` and `used_time` are not backfilled after an import. Changing any ForceNew argument of an imported prepaid instance requires specifying both arguments again, which plans a replacement (refund and recreate).
* `primary_db_instance_name` - (Optional, String, Available since v1.268.0) If the instance is a read-only instance, you must specify the primary instance.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `primary_zone` - (Required, ForceNew, String) Primary Availability Zone.
* `resource_group_id` - (Optional, Computed, String) The resource group ID can be empty. This parameter is not supported for the time being.
* `secondary_zone` - (Optional, ForceNew, String) Secondary availability zone.
* `specified_dn_scale` - (Optional, Bool, Available since v1.285.0) Whether the storage node specification is customized per DN during a class change. Used together with `specified_dn_spec_map_json`.
* `specified_dn_spec_map_json` - (Optional, String, Available since v1.285.0) JSON string describing the per-DN target specification during a class change.
* `storage_pool_name` - (Optional, String, Available since v2.9.0) The name of the storage pool whose storage nodes are removed when `dn_node_count` is decreased. When `delete_dn_ids` is set, the value is sent as `StoragePoolName` together with `DeleteDNIds` on the `UpdatePolarDBXInstanceNode` request. When `delete_dn_ids` is not set, the value does not change the request. This value is local configuration only: the provider does not read it back from the instance, so configure it again after importing the resource. It only takes effect together with a `dn_node_count` decrease and a configured `delete_dn_ids`.
* `storage_type` - (Optional, ForceNew, Computed, String, Available since v1.285.0) Storage type of the instance. Valid values:
  - `custom_local_ssd`: local disk;
  - `cloud_auto`: cloud disk.

  -> **NOTE:** Instances created without an explicit `storage_type` are local disk instances and are reported with `custom_local_ssd`.
* `switch_time` - (Optional, String, Available since v1.285.0) Scheduled switch start time in `yyyy-MM-ddTHH:mm:ssZ` (UTC); the actual switch runs during `[T, T + 30m]`.
* `switch_time_mode` - (Optional, String, Available since v1.285.0) Effective time policy applied to a class change. Valid values:
  - `0`: apply immediately;
  - `1`: apply in the maintenance window.

  -> **NOTE:** `specified_dn_scale`, `specified_dn_spec_map_json`, `switch_time_mode` and `switch_time` are auxiliary parameters attached to a class change. They only take effect when one of `cn_class`, `dn_class` or `dn_storage_space` also changes; modifying only these four fields in isolation is silently ignored on Update.

* `tertiary_zone` - (Optional, ForceNew, String) Third Availability Zone.
* `topology_type` - (Required, ForceNew, String) Topology type:
  - `3azones`: three available areas;
  - `1azone`: Single zone.
* `used_time` - (Optional, ForceNew, Int, Available since v2.8.0) The length of the subscription duration in the unit given by `period`. Required when `pay_type` is `PREPAY`; only valid when `pay_type` is `PREPAY` — a plan with any other `pay_type` is rejected. When `period` is `Year`, valid values are `1` to `3`.
* `vswitch_id` - (Required, ForceNew, String) The ID of the virtual switch.
* `vpc_id` - (Required, ForceNew, String) The VPC ID.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `expire_date` - (String, Available since v2.8.0) The expiration time of a prepaid instance. Empty for pay-as-you-go instances.
* `region_id` - (String) The region ID of the resource
* `status` - (String) The status of the resource

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 61 mins) Used when create the Polardbx Instance.
* `delete` - (Defaults to 61 mins) Used when delete the Polardbx Instance.
* `update` - (Defaults to 61 mins) Used when update the Polardbx Instance.

## Import

Distributed Relational Database Service (DRDS) Polardbx Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_drds_polardbx_instance.example <id>
```
