---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_network_channel"
sidebar_current: "docs-alicloud-resource-polardb-network-channel"
description: |-
  Provides a PolarDB network channel resource.
---

# alicloud_polardb_network_channel

Provides a PolarDB Network Channel resource, which is the network channel of one cluster to a target database. A channel to a PolarDB cluster target carries the replication traffic of PostgreSQL logical replication, and a channel to an external target reaches a database outside Alibaba Cloud.

For information about PolarDB Network Channel and how to use it, see [CreateNetworkChannel](https://www.alibabacloud.com/help/en/polardb/latest/api-polardb-2017-08-01-createnetworkchannel).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** PolarDB exposes no update operation for a network channel. Every argument below forces a new resource, so changing any of them destroys the existing channel and creates another one.

-> **NOTE:** A channel is identified by its name on the source cluster: the create fails when a same-named channel already exists, and the error suggests importing the existing channel. `security_group_id` and `resource_group_id` are not returned by the service, so they keep the configured value after creation and are not restored by an import; set them in the configuration after importing. `target_db_cluster_id`, `target_ip`, `target_port`, `notes` and `vpc_id` are read back from the service but the read keeps the configured value when the service answer is empty, so refresh does not drift state.

-> **NOTE:** A channel to an external target carries the `vpc_id` of the VPC the target endpoint resides in, and is subject to the product prerequisites: the PolarDB documentation requires an Enterprise Edition source cluster and an account enabled for self-built targets. `CreateNetworkChannel` answers `InvalidParameters.Format` when `target_ip` is configured without `vpc_id`, and `UID.NotSupport` when the account is not enabled for self-built targets.

-> **NOTE:** The source cluster runs a maintenance window after the channel is created (observed as the cluster status `Maintaining`, possibly for over an hour). During that window the service hides the cluster's channels: `DescribeNetworkChannel` returns an empty list while the channel still exists, and channel writes are refused with `OperationDenied.DBClusterStatus`. A refresh keeps the resource's state on such an empty read, the create keeps the channel's identity in state from the accepted write until a later read enriches it (a later read that still finds no channel on an operable cluster removes the resource instead), the delete waits for the cluster to become operable again, and an import waits up to 90 minutes for the same answer; a create or delete the window refuses is retried once the cluster becomes operable again, within the action's default timeout (create 90 minutes, delete 120 minutes).

-> **NOTE:** `target_db_cluster_id`, `target_ip`, `target_port`, `notes` and `vpc_id` are optional and computed. When the configuration leaves them out, the service's value is kept in state. Removing one of them from an existing configuration does not clear it or force a replacement: the previous value stays planned and the channel is left unchanged.

## Example Usage

Basic Usage

```terraform
variable "source_db_cluster_id" {
  type        = string
  description = "ID of the existing source PolarDB cluster."
}

variable "target_db_cluster_id" {
  type        = string
  description = "ID of the existing target PolarDB cluster."
}

resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id        = var.source_db_cluster_id
  channel_name         = "replication_to_target"
  target_db_cluster_id = var.target_db_cluster_id
}
```

Channel to an External Database

A channel to an external database points at the target's address instead of at another PolarDB cluster: `target_db_cluster_id` gives way to `target_ip` with `target_port`, and the configuration carries the `vpc_id` of the VPC the target endpoint resides in.

```terraform
variable "source_db_cluster_id" {
  type        = string
  description = "ID of the existing source PolarDB cluster."
}

variable "target_ip" {
  type        = string
  description = "IP address of the target database inside the VPC."
}

variable "target_vpc_id" {
  type        = string
  description = "ID of the VPC the target endpoint resides in."
}

resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id = var.source_db_cluster_id
  channel_name  = "replication_to_external"
  target_ip     = var.target_ip
  target_port   = "5432"
  vpc_id        = var.target_vpc_id
  notes         = "logical replication subscription target"
}
```

The external target is subject to the product prerequisites in the notes above: the create is refused with `InvalidParameters.Format` when an external target is configured without `vpc_id`, and with `UID.NotSupport` when the account is not enabled for self-built targets. Because that account enablement is not part of this repository's CI environment, this example is declared documentation-only in the page contract instead of an executed scenario; its full lifecycle is covered by the acceptance case `TestAccAliCloudPolarDBNetworkChannel_externalTarget`, which runs only on an account the product enabled for self-built targets and is skipped elsewhere.

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, ForceNew, String) The ID of the source cluster that owns the channel.
* `channel_name` - (Required, ForceNew, String) The name of the channel. It consists of lowercase letters, digits and underscores, starts and ends with a letter or a digit, and is at most 64 characters long. Together with `db_cluster_id` it identifies the channel.
* `target_db_cluster_id` - (Optional, ForceNew, Computed, String) The ID of the target cluster when the channel points at another PolarDB cluster. Mutually exclusive with `target_ip` and `target_port`: a configuration that carries both is refused while planning.
* `target_ip` - (Optional, ForceNew, Computed, String) The IP address of the target database when the channel points at an external database. Mutually exclusive with `target_db_cluster_id`: a configuration that carries both is refused while planning.
* `target_port` - (Optional, ForceNew, Computed, String) The port of the target database when the channel points at an external database. Mutually exclusive with `target_db_cluster_id`: a configuration that carries both is refused while planning.
* `notes` - (Optional, ForceNew, Computed, String) The remarks of the channel.
* `vpc_id` - (Optional, ForceNew, Computed, String) The ID of the VPC the channel belongs to. The service does not report the VPC of every channel, so a channel whose VPC is not reported still matches a read that carries this argument. When the service does report VPCs and the same channel name exists in several VPCs of one cluster, include the VPC in the import ID so the read identifies one channel; same-named channels whose VPC is not reported cannot be told apart.
* `security_group_id` - (Optional, ForceNew, String) The ID of the security group the channel uses. The service does not return this argument, so it is kept as configured after creation and an import does not restore it.
* `resource_group_id` - (Optional, ForceNew, String) The ID of the resource group the channel belongs to. The service does not return this argument, so it is kept as configured after creation and an import does not restore it.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It is formatted as `<db_cluster_id>:<channel_name>`, or `<db_cluster_id>:<channel_name>:<vpc_id>` when the configuration sets the VPC.
* `eni_id` - (String) The ID of the elastic network interface the service attaches to the channel.
* `target_type` - (String) The type of the target.
* `region_id` - (String) The region of the channel.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 90 min) Used when creating the channel. The default covers the maintenance window a cluster runs after it gains a channel, during which channel writes are refused.
* `read` - (Defaults to 10 min) Used when reading the channel. An import raises the default to `90` min because the imported state carries only the ID.
* `delete` - (Defaults to 120 min) Used when deleting the channel. The default covers the same maintenance window, during which the delete is refused until the cluster becomes operable again.

## Import

PolarDB network channel can be imported using the source cluster ID and the channel name, e.g.

```shell
$ terraform import alicloud_polardb_network_channel.example pc-123456:replication_to_target
```

When one cluster carries same-named channels in several VPCs, append the VPC ID so the read identifies one channel, e.g.

```shell
$ terraform import alicloud_polardb_network_channel.example pc-123456:replication_to_target:vpc-123456
```

The import ID is `<db_cluster_id>:<channel_name>` or `<db_cluster_id>:<channel_name>:<vpc_id>`. The VPC segment is restored to `vpc_id` in the state when the service does not echo the channel's VPC, so a configuration that sets the same `vpc_id` does not plan a replacement right after importing. The service does not return `security_group_id` or `resource_group_id`, so set them again in the configuration after importing; because every argument forces a new resource, setting a value the channel was not created with destroys the channel and creates another one.
