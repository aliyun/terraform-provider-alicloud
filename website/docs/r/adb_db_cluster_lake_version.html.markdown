---
subcategory: "AnalyticDB for MySQL (ADB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_adb_db_cluster_lake_version"
description: |-
  Provides a Alicloud AnalyticDB for MySQL (ADB) DB Cluster Lake Version resource.
---

# alicloud_adb_db_cluster_lake_version

Provides a AnalyticDB for MySQL (ADB) DB Cluster Lake Version resource.

For information about AnalyticDB for MySQL (ADB) DB Cluster Lake Version and how to use it, see [What is DB Cluster Lake Version](https://www.alibabacloud.com/help/en/analyticdb-for-mysql/developer-reference/api-adb-2021-12-01-createdbcluster).

-> **NOTE:** Available since v1.190.0.

-> **NOTE:** Destroying a `Subscription` instance fails with an error since v2.1.0. To destroy it, convert the instance to `PayAsYouGo` by setting `payment_type = "PayAsYouGo"` and re-applying, set `force_delete = true` to convert it automatically before deletion (available since v2.8.0), or unsubscribe it in the Alibaba Cloud console. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** The `conversion_legacy_compute_resource` and `conversion_legacy_storage_resource` markers are local conversion bookkeeping and cannot be reconstructed by the public Describe API. After importing a previously converted cluster, or after upgrading the Provider when the existing state predates these markers, remove the old LegacyForm `compute_resource` and `storage_resource` values from the configuration before planning or applying. The refreshed or imported state retains the converted values returned by the service. Subsequent explicit `compute_resource` or `storage_resource` values are treated as new scaling requests; do not keep the pre-conversion values as configuration residue after either migration.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_adb_db_cluster_lake_version&exampleId=44a0d0ac-5708-e0a7-dcbd-889815af140cbc29256a&activeTab=example&spm=docs.r.adb_db_cluster_lake_version.0.44a0d0ac57&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

# The example creates its own network, so it does not depend on any
# pre-existing VPC or vSwitch.
resource "alicloud_vpc" "default" {
  vpc_name   = "tf-example-lake-version"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id    = "cn-beijing-f"
}

resource "alicloud_adb_db_cluster_lake_version" "default" {
  db_cluster_version                 = "5.0"
  vpc_id                             = alicloud_vpc.default.id
  vswitch_id                         = alicloud_vswitch.default.id
  zone_id                            = "cn-beijing-f"
  payment_type                       = "PayAsYouGo"
  product_form                       = "LegacyForm"
  compute_resource                   = "16ACU"
  storage_resource                   = "0ACU"
  routing_controller_node_size       = "4"
  routing_controller_node_count_paid = 2
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_adb_db_cluster_lake_version&spm=docs.r.adb_db_cluster_lake_version.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `db_cluster_version` - (Required, ForceNew, String) The version of the cluster. Valid values: `5.0`.
* `vpc_id` - (Required, ForceNew, String) The vpc ID of the resource.
* `vswitch_id` - (Required, ForceNew, String) The ID of the vSwitch.
* `zone_id` - (Required, ForceNew, String) The zone ID of the resource.
* `payment_type` - (Required, String) The payment type of the resource. Valid values: `PayAsYouGo`, `Subscription`.

  -> **NOTE:** From version 1.245.0, `payment_type` can be set to `Subscription`. From version 1.272.0, `payment_type` can be modified.
* `force_delete` - (Optional, Bool, Available since v2.8.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is converted to `PayAsYouGo` before deletion, which settles the remaining subscription period. Defaults to `false`.
* `secondary_vswitch_id` - (Optional, ForceNew, String, Available since v1.248.0) The ID of the secondary zone.
* `secondary_zone_id` - (Optional, ForceNew, String, Available since v1.248.0) The ID of the secondary vSwitch.
* `product_form` - (Optional, Computed, String, Available since v1.245.0) The product form of the cluster. Valid values:
  - `IntegrationForm`: Integrated.
  - `LegacyForm`: Data Lakehouse Edition.

  -> **NOTE:** From version 2.9.0, an existing `LegacyForm` cluster can be upgraded in-place to `IntegrationForm` without recreating the resource — the cluster keeps the same cluster ID. The reverse conversion (from `IntegrationForm` back to `LegacyForm`) has no in-place path: the server rejects it, so changing `product_form` back to `LegacyForm` forces the resource to be replaced (destroyed and recreated) instead. When upgrading to `IntegrationForm`, set `reserved_node_size` and `reserved_node_count` together. The in-place upgrade converts the cluster to the Enterprise edition; the conversion target version is derived automatically, so `product_version` (ForceNew) does not need to be set. After the upgrade the server re-shapes the resources: the legacy `compute_resource` is cleared (`0ACU`), the reserved-node pair takes over the compute, and `product_version` is refreshed to `EnterpriseVersion`. `compute_resource`, `storage_resource` and `product_version` are Optional+Computed, so the re-shaped values do not raise a diff while they stay unset in the configuration; from version 2.9.0 the exact LegacyForm values captured during the conversion also do not raise a diff when they remain in the configuration. Setting `compute_resource` or `storage_resource` to a different value after the conversion is a new scaling request and is sent to `ModifyDBCluster`; when the new values are set in the same configuration as the conversion, the provider sends them in a second request after the conversion reaches `Running`. The service either applies the scaling or returns its own validation error.
* `product_version` - (Optional, ForceNew, Computed, String, Available since v1.245.0) The edition of the cluster. Valid values:
  - `BasicVersion`: Basic Edition.
  - `EnterpriseVersion`: Enterprise Edition.

  -> **NOTE:** `product_version` must be specified only when `product_form` is set to `IntegrationForm`.
* `compute_resource` - (Optional, Computed, String) The computing resources of the cluster.
* `storage_resource` - (Optional, Computed, String) The storage resources of the cluster.
* `reserved_node_size` - (Optional, Computed, String, Available since v1.245.0) The specifications of reserved resource nodes.
* `reserved_node_count` - (Optional, Computed, Int, Available since v1.245.0) The number of reserved resource nodes.
* `routing_controller_node_size` - (Optional, Computed, String, Available since v2.9.0) The specifications of the routing controller (RC) node, in ACU. The value is a numeric string, such as `4`. The available specifications are subject to the sales configuration of the destination region.
* `routing_controller_node_count_paid` - (Optional, Computed, Int, Available since v2.9.0) The number of purchased routing controller (RC) nodes. Valid values: `1` to `128` when the cluster is created, and `0` to `128` when the cluster is modified (the modification accepts `0` to scale the paid RC nodes down to zero).

  -> **NOTE:** From version v2.9.0, the RC parameters `routing_controller_node_size` and `routing_controller_node_count_paid` must be specified together when you purchase a cluster with RC nodes; the server rejects a request that contains only one of them. Both parameters can be modified after resource creation. An update request always includes both values; when only one is changed in configuration, the other is taken from the current state.
* `disk_encryption` - (Optional, Bool, ForceNew, Available since v1.245.0) Specifies whether to enable disk encryption. Valid values: `true`, `false`.
* `kms_id` - (Optional, ForceNew, String, Available since v1.245.0) The ID of the key that is used to encrypt disk data. `kms_id` is valid only when `disk_encryption` is set to `true`.
* `security_ips` - (Optional, Computed, String, Available since v1.198.0) The IP addresses in an IP address whitelist of a cluster. Separate multiple IP addresses with commas (,). You can add a maximum of 500 different IP addresses to a whitelist. The entries in the IP address whitelist must be in one of the following formats:
  - IP addresses, such as 10.23.XX.XX.
  - CIDR blocks, such as 10.23.xx.xx/24. In this example, 24 indicates that the prefix of each IP address in the IP whitelist is 24 bits in length. You can replace 24 with a value within the range of 1 to 32.
* `enable_ssl` - (Optional, Computed, Bool, Available since v1.245.0) Specifies whether to enable SSL encryption. Valid values: `true`, `false`. Removing `enable_ssl` from the configuration retains the current SSL state; set `false` explicitly to disable SSL encryption.

  -> **NOTE:** `enable_ssl` only enables or disables SSL encryption. To renew the SSL certificate of an existing cluster, use the [`alicloud_adb_db_cluster_lake_version_ssl_certificate_renew` action](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/actions/adb_db_cluster_lake_version_ssl_certificate_renew) (available since v2.9.0, requires Terraform 1.14 or later); a certificate renewal is a repeatable operation and is deliberately not modelled on this resource.
* `db_cluster_description` - (Optional, Computed, String, Available since v1.198.0) The description of the cluster.
* `resource_group_id` - (Optional, Computed, String, Available since v1.211.1) The ID of the resource group.
* `period` - (Optional, Int, Available since v1.245.0) The subscription period of the subscription cluster. Valid values: `1` to `9`, `12`, `24`, `36`.
* `enable_default_resource_group` - (Optional, Bool) Whether to enable default allocation of resources to `user_default` resource groups.
* `source_db_cluster_id` - (Optional, String, Available since v1.211.1) The ID of the source AnalyticDB for MySQL Data Warehouse Edition cluster.

  -> **NOTE:** The parameter is immutable after resource creation. It is only sent in the CreateDBCluster request; modifying it on an existing cluster has no effect.
* `backup_set_id` - (Optional, String, Available since v1.211.1) The ID of the backup set that you want to use to restore data.

  -> **NOTE:** The parameter is immutable after resource creation. It is only sent in the CreateDBCluster request; modifying it on an existing cluster has no effect.
* `restore_type` - (Optional, String, Available since v1.211.1) The method that you want to use to restore data. Valid values:
  - `backup`: Restores data from a backup set.
  - `timepoint`: Restores data to a point in time.

  -> **NOTE:** `backup` requires `source_db_cluster_id` and `backup_set_id`.

  -> **NOTE:** `timepoint` requires `source_db_cluster_id` and `restore_to_time`.

  -> **NOTE:** The parameter is immutable after resource creation. It is only sent in the CreateDBCluster request; modifying it on an existing cluster has no effect.
* `restore_to_time` - (Optional, String, Available since v1.211.1) The point in time to which you want to restore data from the backup set.

  -> **NOTE:** The parameter is immutable after resource creation. It is only sent in the CreateDBCluster request; modifying it on an existing cluster has no effect.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of DBCluster Lake Version.
* `status` - (String) The status of the resource.
* `commodity_code` - (String) The name of the service.
* `engine` - (String) The engine of the database.
* `engine_version` - (String) The engine version of the database.
* `expire_time` - (String) The time when the cluster expires.
* `expired` - (Bool) Indicates whether the cluster has expired.
* `lock_mode` - (String) The lock mode of the cluster.
* `lock_reason` - (String) The reason why the cluster is locked.
* `port` - (String) The port that is used to access the cluster.
* `connection_string` - (String) The endpoint of the cluster.
* `create_time` - (String) The createTime of the cluster.
* `ssl_connection_string` - (String, Available since v2.9.0) The SSL connection string of the cluster.
* `ssl_expire_time` - (String, Available since v2.9.0) The expiration time of the SSL certificate.
* `conversion_legacy_compute_resource` - (String, Available since v2.9.0) The LegacyForm compute value captured during the in-place conversion, used only to distinguish conversion residue from later scaling.
* `conversion_legacy_storage_resource` - (String, Available since v2.9.0) The LegacyForm storage value captured during the in-place conversion, used only to distinguish conversion residue from later scaling.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 50 mins) Used when create the DB Cluster Lake Version.
* `update` - (Defaults to 72 mins) Used when update the DB Cluster Lake Version.
* `delete` - (Defaults to 90 mins) Used when delete the DB Cluster Lake Version. The default covers the `force_delete` flow, where the instance is converted to `PayAsYouGo` first and the conversion of a freshly purchased subscription order can be rejected for tens of minutes until the order settles.

## Import

AnalyticDB for MySQL (ADB) DB Cluster Lake Version can be imported using the id, e.g.

```shell
$ terraform import alicloud_adb_db_cluster_lake_version.example <id>
```
