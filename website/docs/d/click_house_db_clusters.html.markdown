---
subcategory: "Click House"
layout: "alicloud"
page_title: "Alicloud: alicloud_click_house_db_clusters"
sidebar_current: "docs-alicloud-datasource-click-house-db-clusters"
description: |-
  Provides a list of Click House DBCluster to the user.
---

# alicloud_click_house_db_clusters

This data source provides the Click House DBCluster of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_click_house_db_cluster" "default" {
  db_cluster_version      = "20.3.10.75"
  category                = "Basic"
  db_cluster_class        = "S8"
  db_cluster_network_type = "vpc"
  db_node_group_count     = "1"
  payment_type            = "PayAsYouGo"
  db_node_storage         = "500"
  storage_type            = "cloud_essd"
  vswitch_id              = "your_vswitch_id"
}

data "alicloud_click_house_db_clusters" "default" {
  ids = [alicloud_click_house_db_cluster.default.id]
}
output "db_cluster" {
  value = data.alicloud_click_house_db_clusters.default.ids.0
}

```

## Argument Reference

The following arguments are supported:

* `db_cluster_description` - (Optional, String) The DBCluster description.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of DBCluster IDs.
* `status` - (Optional, String) The status of the resource. Valid values: `Running`,`Creating`,`Deleting`,`Restarting`,`Preparing`,.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `clusters` - A list of Click House DBClusters. Each element contains the following attributes:

---

### `clusters`

* `ali_uid` - (String) Alibaba Cloud account Id.
* `bid` - (String) The ID of the business process flow.
* `category` - (String) Instance family values include: Basic: Basic edition; HighAvailability: high availability edition.
* `commodity_code` - (String) The Commodity Code of the DBCluster.
* `connection_string` - (String) Connection string.
* `create_time` - (String) The creation time of the resource.
* `db_cluster_description` - (String) The DBCluster description.
* `id` - (String) The DBCluster id.
* `db_cluster_network_type` - (String) The DBCluster network type.
* `db_cluster_type` - (String) The DBCluster type.
* `db_node_class` - (String) The node class of the DBCluster.
* `db_node_count` - (String) The node count of the DBCluster.
* `db_node_storage` - (String) The node storage of the DBCluster.
* `encryption_key` - (String) Key management service KMS key ID.
* `encryption_type` - (String) Currently only supports ECS disk encryption, with a value of CloudDisk, not encrypted when empty.
* `engine` - (String) The Engine of the DBCluster.
* `engine_version` - (String) The engine version of the DBCluster.
* `expire_time` - (String) The expiration time of the DBCluster.
* `db_cluster_id` - (String) The ID of the DBCluster.
* `is_expired` - (String) If the instance has expired.
* `lock_mode` - (String) The lock mode of the DBCluster.
* `lock_reason` - (String) Lock reason of the DBCluster.
* `maintain_time` - (String) Examples of the maintenance window, in the format of hh:mmZ-hh:mm Z.
* `payment_type` - (String) The payment type of the resource. Valid values: `PayAsYouGo`,`Subscription`.
* `port` - (Int) Connection port.
* `public_connection_string` - (String) A public IP address for the connection.
* `public_port` - (String) Public network port.
* `scale_out_status` - Scale state.
* `storage_type` - (String) Storage type of DBCluster. Valid values: `cloud_essd`, `cloud_efficiency`, `cloud_essd_pl2`, `cloud_essd_pl3`.
* `support_backup` - (Int) Support fallback scheme.
* `support_https_port` - (Bool) The system supports http port number.
* `support_mysql_port` - (Bool) Supports Mysql, and those of the ports.
* `vpc_cloud_instance_id` - (String) Virtual Private Cloud (VPC cloud instance ID.
* `vpc_id` - (String) The VPC ID of the DBCluster.
* `vswitch_id` - (String) The vswitch id of the DBCluster.
* `zone_id` - (String) The zone ID of the DBCluster.
* `control_version` - (String) The control version of the DBCluster.
* `status` - (String) The status of the DBCluster. Valid values: `Running`,`Creating`,`Deleting`,`Restarting`,`Preparing`.
* `db_cluster_access_white_list` - The db cluster access white list.

---

### `clusters-scale_out_status`

* `progress` - (String) Process.
* `ratio` - (String) Efficiency.

---

### `clusters-db_cluster_access_white_list`

* `db_cluster_ip_array_name` - (String) Whitelist group name.
* `security_ip_list` - (String) The IP address list under the whitelist group.
