---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_network_channel"
sidebar_current: "docs-alicloud-resource-polardb-network-channel"
description: |-
  Provides a PolarDB network channel resource.
---

# alicloud_polardb_network_channel

Provides a PolarDB network channel resource using `CreateNetworkChannel`, `DescribeNetworkChannel`, and `DeleteNetworkChannel`.

-> **NOTE:** Available since v2.5.0.

The source cluster and destination must already exist and meet the PolarDB network channel prerequisites. This resource manages only the named channel, not its clusters, VPC, security group, or underlying network interface. There is no modify API; changing a configurable argument replaces the channel and can interrupt traffic. Before destroying a channel, ensure that no applications depend on it.

## Example Usage

```terraform
variable "source_cluster_id" {
  type = string
}

variable "target_cluster_id" {
  type = string
}

resource "alicloud_polardb_network_channel" "default" {
  db_cluster_id        = var.source_cluster_id
  channel_name         = "terraform_channel"
  target_db_cluster_id = var.target_cluster_id
  notes                = "Managed by Terraform"
}
```

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, ForceNew, Available since v2.5.0) The source PolarDB cluster ID.
* `channel_name` - (Required, ForceNew, Available since v2.5.0) The channel name, 1 to 64 lowercase letters, digits, or underscores. It must start and end with a letter or digit.
* `target_db_cluster_id` - (Optional, Computed, ForceNew, Available since v2.5.0) The destination PolarDB cluster ID. For a PolarDB destination, provide this argument.
* `target_ip` - (Optional, Computed, ForceNew, Available since v2.5.0) The destination IP address, for destinations addressed by IP rather than cluster ID.
* `target_port` - (Optional, Computed, ForceNew, Available since v2.5.0) The destination port from 1 to 65535, expressed as a string.
* `notes` - (Optional, Computed, ForceNew, Available since v2.5.0) Notes about the channel.
* `vpc_id` - (Optional, Computed, ForceNew, Available since v2.5.0) The VPC ID of the access endpoint. This value is also used to scope describe and delete requests.
* `resource_group_id` - (Optional, ForceNew, Available since v2.5.0) The resource group ID used to scope requests. The API does not return this argument during import.
* `security_group_id` - (Optional, ForceNew, Available since v2.5.0) The security group associated with the first reverse endpoint created in the VPC. This create-only argument is not returned by the describe API and cannot be recovered during import.

## Attributes Reference

The following attributes are exported:

* `id` - (Available since v2.5.0) The resource ID, formatted as `<db_cluster_id>:<channel_name>`.
* `region_id` - (Available since v2.5.0) The channel's region.
* `target_type` - (Available since v2.5.0) The destination type returned by PolarDB.
* `eni_id` - (Available since v2.5.0) The elastic network interface ID used by the reverse-access link. Empty when the API does not return it.

## Timeouts

* `create` - (Defaults to 10 mins) Used when creating the channel and waiting for it to become visible.
* `read` - (Defaults to 5 mins) Used when reading the channel.
* `delete` - (Defaults to 10 mins) Used when deleting the channel and waiting for its absence.

## Import

Network channels can be imported using the source cluster ID and channel name:

```shell
terraform import alicloud_polardb_network_channel.default pc-example:existing_channel
```
