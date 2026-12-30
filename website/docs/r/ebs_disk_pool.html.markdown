---
subcategory: "Elastic Block Storage (EBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ebs_disk_pool"
description: |-
  Provides an Alicloud Elastic Block Storage(EBS) DiskPool resource.
---

# alicloud_ebs_disk_pool

Provides an Agentic DiskPool resource. A DiskPool is an elastic block storage pool designed for AI Agent workloads.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_ebs_disk_pool" "default" {
  zone_id     = "cn-shanghai-f"
  capacity_gb = 10240
  type        = "Standard"
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, ForceNew, String) The zone ID of the DiskPool. It cannot be changed after creation.
* `capacity_gb` - (Required, Int) The capacity of the DiskPool in GB. You can increase or decrease the capacity in place. When shrinking the pool, the new capacity must be at least the total capacity of all cloud disks in the pool and must meet the minimum capacity required by the service. If you enable `enable_auto_expand`, use `lifecycle { ignore_changes = [capacity_gb] }` to prevent Terraform from undoing automatic expansion.
* `type` - (Required, String) The type of the DiskPool. Valid value: `Standard`. It cannot be changed after creation.
* `region_id` - (Optional, ForceNew, Computed, String) The region ID of the DiskPool. It must match the region configured on the provider; a mismatch is rejected because the requests are signed and routed for the provider region. If omitted at creation, the region configured on the provider is used. Removing it from the configuration of an existing DiskPool keeps the current state value; changing it forces replacement. If the provider region changes while the DiskPool is already in the state, remove the resource from the state with `terraform state rm` (or point the provider back at the DiskPool's region) before applying again.
* `disk_pool_name` - (Optional, ForceNew, Computed, String) The name of the DiskPool. It is accepted only at creation; changing it replaces the DiskPool. If omitted at creation, the service assigns a name. Removing it from the configuration of an existing DiskPool keeps the current remote name; setting a different value replaces the DiskPool.
* `enable_auto_expand` - (Optional, Computed, Bool) Whether automatic capacity expansion is enabled. Defaults to `false` when not set (the service default). You can enable or disable it in place; setting it to `false` explicitly disables automatic expansion without replacing the DiskPool. Removing it from the configuration of an existing DiskPool keeps the current remote value.
* `expand_target_threshold` - (Optional, Computed, Float) The capacity expansion step ratio used by automatic capacity expansion: the expanded capacity equals the DiskPool total capacity multiplied by this ratio. Valid values: `0.1` to `1`. Defaults to `0.1` when not set (the service default). You can change it in place without replacing the DiskPool; the other automatic expansion settings that are not changed keep their current remote values. Removing it from the configuration of an existing DiskPool keeps the current remote value. The value is read back from the `AutoResizePolicy` of the DiskPool because the GetDiskPool API does not return it as a top-level field; the service omits it from the policy while `enable_auto_expand` is `false`, so the provider then keeps the last known value in state and an imported disabled DiskPool does not restore it until it is configured again.
* `expand_trigger_free_threshold` - (Optional, Computed, Float) The free-capacity trigger ratio for automatic capacity expansion: expansion is triggered when the remaining capacity percentage is less than or equal to this value. Valid values: `0.1` to `0.5`. Defaults to `0.4` when not set (the service default). You can change it in place without replacing the DiskPool; the other automatic expansion settings that are not changed keep their current remote values. Removing it from the configuration of an existing DiskPool keeps the current remote value. The value is read back from the `AutoResizePolicy` of the DiskPool because the GetDiskPool API does not return it as a top-level field; the service omits it from the policy while `enable_auto_expand` is `false`, so the provider then keeps the last known value in state and an imported disabled DiskPool does not restore it until it is configured again.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the DiskPool. Same as `disk_pool_id`.
* `disk_pool_id` - The ID of the DiskPool, for example `dp-cn-r5gejruiexazzyn4`.
* `status` - The status of the DiskPool. Valid values: `Creating`, `Running` and `Deleting`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the DiskPool.
* `update` - (Defaults to 30 mins) Used when updating the DiskPool capacity or automatic capacity expansion settings.
* `delete` - (Defaults to 30 mins) Used when deleting the DiskPool.

## Import

DiskPool can be imported using the id, e.g.

```shell
$ terraform import alicloud_ebs_disk_pool.example <id>
```
